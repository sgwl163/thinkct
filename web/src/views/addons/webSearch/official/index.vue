<template>
  <n-card title="官网认证" :bordered="false" class="proCard">
    <n-empty v-if="!can('list')" description="无查看权限" />
    <template v-else>
      <BasicForm @register="register" @submit="search" @reset="search" @keyup.enter="submit()" />
      <BasicTable
        ref="table"
        :request="load"
        :columns="columns"
        :action-column="actionColumn"
        :row-key="rowKey"
        :scroll-x="1575"
        :resize-height-offset="-10000"
      >
        <template #tableTitle>
          <n-space>
            <n-button v-if="can('submit')" type="primary" @click="showList('owners')"
              >直接认证 / 重新认证</n-button
            >
            <n-button @click="showList('legacy')">旧核验待复核</n-button>
            <n-button @click="showList('expiring')">30 天内到期</n-button>
            <n-button @click="showList()">认证记录</n-button>
          </n-space>
        </template>
      </BasicTable>
    </template>
  </n-card>
  <n-modal
    :show="!!selected"
    preset="card"
    class="official-modal"
    :title="titles[mode]"
    :mask-closable="false"
    :closable="!saving"
    :close-on-esc="!saving"
    content-scrollable
    @update:show="close"
  >
    <n-space v-if="selected" vertical>
      <strong class="break-all"
        >#{{ selected.advertiserId }} · {{ selected.brand }} · {{ selected.host }}</strong
      >
      <n-text
        >{{ statuses[selected.status] }} {{ selected.id ? ` · 记录 #${selected.id}` : '' }}</n-text
      >
      <n-descriptions v-if="detail" bordered :column="2" size="small" label-placement="top">
        <n-descriptions-item label="证明方式">{{ methods[detail.method] }}</n-descriptions-item>
        <n-descriptions-item label="内部凭据编号">{{ detail.reference }}</n-descriptions-item>
        <n-descriptions-item label="处理原因">{{ detail.reason || '—' }}</n-descriptions-item>
        <n-descriptions-item label="申请人 ID / 时间"
          >{{ detail.applicantId }} · {{ detail.createdAt }}</n-descriptions-item
        >
        <n-descriptions-item label="审核人 ID / 时间"
          >{{ detail.reviewerId || '—' }} · {{ detail.reviewedAt || '—' }}</n-descriptions-item
        >
        <n-descriptions-item label="到期时间">{{ detail.expiresAt || '—' }}</n-descriptions-item>
        <n-descriptions-item label="撤销人 ID / 时间"
          >{{ detail.revokerId || '—' }} · {{ detail.revokedAt || '—' }}</n-descriptions-item
        >
        <n-descriptions-item label="原记录 ID">{{ detail.parentId || '—' }}</n-descriptions-item>
      </n-descriptions>
      <n-form v-else :disabled="saving">
        <template v-if="mode === 'submit' || mode === 'renew'">
          <n-form-item label="证明方式" required
            ><n-select v-model:value="method" :options="methodOptions"
          /></n-form-item>
          <n-form-item label="内部凭据编号" required
            ><n-input
              v-model:value="reference"
              maxlength="80"
              show-count
              placeholder="仅限中英文、数字、._/-，禁止填写网址"
          /></n-form-item>
        </template>
        <n-form-item
          v-if="mode === 'approve' || mode === 'submit' || mode === 'renew'"
          label="认证到期时间"
          required
        >
          <n-date-picker v-model:value="expiresAt" type="datetime" clearable />
          <span class="text-xs text-gray-500">按本地时间选择，到期后官网标识自动失效。</span>
        </n-form-item>
        <n-form-item v-else label="处理原因" required
          ><n-input v-model:value="reason" type="textarea" maxlength="300" show-count
        /></n-form-item>
      </n-form>
    </n-space>
    <template #footer
      ><n-space justify="end">
        <n-button :disabled="saving" @click="close">关闭</n-button>
        <n-button v-if="mode !== 'view'" :loading="saving" type="primary" @click="save"
          >确认{{ titles[mode] }}</n-button
        >
      </n-space></template
    >
  </n-modal>
</template>
<script setup lang="ts">
  import { h, onDeactivated, ref, watch } from 'vue';
  import { useRoute } from 'vue-router';
  import { useMessage } from 'naive-ui';
  import { BasicForm, useForm, type FormSchema } from '@/components/Form';
  import { BasicTable, TableAction } from '@/components/Table';
  import { usePermission } from '@/hooks/web/usePermission';
  import {
    Approve,
    List,
    Reject,
    Renew,
    Revoke,
    Submit,
    View,
    type Certification,
    type Detail,
    type Filters,
    type Method,
    type Owner,
    type Result,
  } from '@/api/addons/webSearch/official';
  import { statuses, methods, validReference } from './model';

  const titles = {
    view: '详情',
    submit: '直接认证',
    renew: '续期',
    approve: '通过',
    reject: '驳回',
    revoke: '撤销',
  };
  type Mode = keyof typeof titles;
  type Row = Owner | Certification;
  const { hasPermission } = usePermission();
  const message = useMessage();
  const route = useRoute();
  const table = ref();
  const selected = ref<Row>();
  const detail = ref<Detail>();
  const mode = ref<Mode>('view');
  const method = ref<Method>('registry');
  const reference = ref('');
  const reason = ref('');
  const expiresAt = ref<number | null>(null);
  const saving = ref(false);
  const methodOptions = Object.entries(methods).map(([value, label]) => ({ value, label }));
  const options = Object.entries(statuses)
    .filter(([value]) => value !== 'none')
    .map(([value, label]) => ({ value, label }));
  options.push(
    { value: 'expiring', label: '30 天内到期' },
    { value: 'owners', label: '全部广告主（认证清单）' }
  );
  function routeFilters(): Filters {
    const id = Number(route.query.advertiserId);
    return Number.isSafeInteger(id) && id > 0 ? { advertiserId: id } : {};
  }
  let filters = routeFilters();
  const schemas: FormSchema[] = [
    {
      field: 'keyword',
      component: 'NInput',
      label: '关键词',
      componentProps: { clearable: true, placeholder: '品牌或官网主机' },
    },
    {
      field: 'advertiserId',
      component: 'NInputNumber',
      label: '广告主 ID',
      defaultValue: filters.advertiserId,
      componentProps: { min: 1, precision: 0, clearable: true },
    },
    {
      field: 'status',
      component: 'NSelect',
      label: '状态 / 清单',
      componentProps: { clearable: true, options, placeholder: '全部认证记录' },
    },
  ];
  const [register, { setFieldsValue, submit }] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4' },
    labelWidth: 100,
    schemas: ref(schemas),
  });
  function search(values: Filters = {}) {
    filters = Object.fromEntries(Object.entries(values).filter(([, v]) => v != null && v !== ''));
    table.value?.reload({ page: 1 });
  }
  function showList(status?: Filters['status'], advertiserId = filters.advertiserId) {
    void setFieldsValue({
      keyword: '',
      status: status ?? null,
      advertiserId: advertiserId ?? null,
    });
    search({ status, advertiserId });
  }
  watch(
    () => route.fullPath,
    () => {
      if (route.name === 'addons_webSearch_official' && can('list')) {
        filters = routeFilters();
        showList();
      }
    }
  );
  let latest: Promise<Result>;
  function load({ page, pageSize }: { page: number; pageSize: number }) {
    if (!can('list'))
      return Promise.resolve({ page, pageSize, list: [], totalCount: 0, pageCount: 0 });
    const pending: Promise<Result> = List({ page, pageSize, ...filters }).then((result) =>
      latest === pending ? result : latest
    );
    latest = pending;
    return pending;
  }
  function rowKey(row: Row) {
    return `${row.advertiserId}-${row.id}`;
  }
  const columns = [
    { title: '记录 ID', key: 'id', width: 95, render: (r: Row) => r.id || '—' },
    { title: '广告主 ID', key: 'advertiserId', width: 110 },
    { title: '品牌', key: 'brand', width: 155, ellipsis: { tooltip: true } },
    { title: '官网主机', key: 'host', width: 200, ellipsis: { tooltip: true } },
    {
      title: '认证状态',
      key: 'status',
      width: 135,
      render: (r: Row) => statuses[r.status] || r.status,
    },
    {
      title: '申请人 ID',
      key: 'applicantId',
      width: 110,
      render: (r: Certification) => r.applicantId || '—',
    },
    {
      title: '申请时间 (UTC)',
      key: 'createdAt',
      width: 220,
      render: (r: Certification) => r.createdAt || '—',
    },
    {
      title: '到期时间 (UTC)',
      key: 'expiresAt',
      width: 220,
      render: (r: Certification) => r.expiresAt || '—',
    },
  ];
  function can(action: Mode | 'list') {
    return hasPermission([`/webSearch/official/${action}`]);
  }
  function allowed(action: Mode, row: Row) {
    if (!can(action)) return false;
    if (action === 'submit')
      return row.id === 0 && ['none', 'legacy', 'rejected', 'revoked'].includes(row.status);
    if (!row.id || !('version' in row)) return false;
    if (action === 'view') return true;
    if (action === 'renew') return row.status === 'approved' || row.status === 'expired';
    if (action === 'revoke') return row.status === 'approved';
    return row.status === 'pending';
  }
  const actionColumn = {
    title: '操作',
    key: 'action',
    fixed: 'right' as const,
    width: 300,
    render(row: Row) {
      const actions = (Object.keys(titles) as Mode[])
        .filter((action) => allowed(action, row))
        .map((action) => ({ label: titles[action], onClick: () => open(action, row) }));
      if (can('list'))
        actions.push({ label: '历史', onClick: async () => showList(undefined, row.advertiserId) });
      return h(TableAction as any, { actions });
    },
  };
  let serial = 0;
  function close() {
    serial++;
    selected.value = undefined;
    detail.value = undefined;
    reference.value = '';
    reason.value = '';
    method.value = 'registry';
    expiresAt.value = null;
  }
  onDeactivated(close);
  async function open(action: Mode, row: Row) {
    if (saving.value || !allowed(action, row)) return;
    close();
    const current = serial;
    const data = action === 'view' ? await View(row.id) : undefined;
    if (current !== serial) return;
    mode.value = action;
    detail.value = data;
    selected.value = data ?? row;
  }
  async function save() {
    const row = selected.value;
    const action = mode.value;
    if (!row || saving.value || action === 'view' || !allowed(action, row)) return;
    const { id, advertiserId, ownerVersion } = row;
    saving.value = true;
    try {
      if (action === 'submit' || action === 'renew') {
        if (!validReference(reference.value))
          return message.warning(
            '请填写 1–80 字内部凭据编号，仅限中英文、数字和 ._/-，不能填写网址'
          );
        if (!expiresAt.value || expiresAt.value <= Date.now())
          return message.warning('请选择未来的认证到期时间');
        const payload = {
          advertiserId,
          ownerVersion,
          method: method.value,
          reference: reference.value,
          expiresAt: new Date(expiresAt.value).toISOString(),
        };
        if (action === 'submit') {
          await Submit(payload);
        } else if ('version' in row) {
          if (row.expiresAt && expiresAt.value <= Date.parse(row.expiresAt))
            return message.warning('续期时间必须晚于原认证到期时间');
          await Renew({ ...payload, id, version: row.version });
        }
      } else if ('version' in row) {
        const target = { id, advertiserId, version: row.version };
        if (action === 'approve') {
          if (!expiresAt.value || expiresAt.value <= Date.now())
            return message.warning('请选择未来的到期时间');
          await Approve({ ...target, expiresAt: new Date(expiresAt.value).toISOString() });
        } else {
          const text = reason.value.trim();
          if (!text || text.length > 300) return message.warning('请填写 1–300 字原因');
          await (action === 'reject' ? Reject : Revoke)({ ...target, reason: text });
        }
      }
      message.success(`${titles[action]}成功`);
      close();
      if (action === 'submit' || action === 'renew') showList(undefined, advertiserId);
      else table.value?.reload();
    } finally {
      saving.value = false;
    }
  }
</script>
<style>
  .official-modal {
    width: min(520px, 94vw);
    max-height: 82vh;
    overflow-wrap: anywhere;
  }
  .official-modal .n-card__content {
    max-height: 64vh;
    overflow-y: auto;
  }
</style>
