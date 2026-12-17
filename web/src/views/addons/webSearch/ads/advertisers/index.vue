<template>
  <AdTable
    ref="table"
    title="广告主管理"
    page="advertisers"
    :columns="columns"
    :request="List"
    :action-column="actionColumn"
    :width="1630"
  >
    <n-button type="primary" v-if="can('advertisers/edit')" @click="open()"
      >新建广告主</n-button
    ></AdTable
  >
  <n-modal
    v-model:show="visible"
    preset="card"
    :title="readonly ? '广告主详情' : form.id ? '编辑广告主' : '新建广告主'"
    :mask-closable="false"
    style="width: min(580px, 96vw)"
  >
    <n-form label-placement="left" label-width="116" :disabled="readonly || saving">
      <n-form-item label="企业或品牌" required
        ><n-input v-model:value="form.brand" maxlength="100"
      /></n-form-item>
      <n-form-item label="官网主机" required
        ><n-input
          v-model:value="form.host"
          placeholder="www.example.com（不带协议和路径）"
          maxlength="253"
      /></n-form-item>
      <n-form-item v-if="form.id" label="官网认证"
        ><n-text
          >{{ officialLabel(form) }} · 到期时间 {{ form.officialExpiresAt || '—' }}</n-text
        ></n-form-item
      >
      <n-form-item label="官网图标"
        ><AssetInput v-model:value="form.iconPath" :readonly="readonly || saving"
      /></n-form-item>
      <n-form-item label="联系人归属"
        ><n-input v-model:value="form.contactOwner" placeholder="内部负责人或团队" maxlength="100"
      /></n-form-item>
      <n-form-item v-if="form.id" label="状态"
        ><n-select v-model:value="form.status" disabled :options="statuses"
      /></n-form-item>
      <n-alert v-if="!form.id" type="info"
        >新建广告主默认停用。保存后可由有权限的运营人员在列表中启用。</n-alert
      >
      <n-alert v-else type="warning"
        >更新品牌、主机或图标后，受影响的推广计划需重新审核。停用广告主将暂停其投放。</n-alert
      ></n-form
    >
    <template #footer
      ><n-space justify="end"
        ><n-button @click="visible = false">关闭</n-button
        ><n-button v-if="!readonly" :loading="saving" type="primary" @click="save"
          >保存</n-button
        ></n-space
      ></template
    >
  </n-modal>
</template>
<script setup lang="ts">
  import { h, ref } from 'vue';
  import { NButton, useDialog, useMessage } from 'naive-ui';
  import AdTable from '../AdTable.vue';
  import AssetInput from '../AssetInput.vue';
  import { actions, col, dictCol, can, options, adImageSource, useNavigation } from '../model';
  import { useRouter } from 'vue-router';
  import { List, View, Edit, Status } from '@/api/addons/webSearch/ads/advertisers';
  import type { Advertiser } from '@/api/addons/webSearch/ads/types';
  import { usePermission } from '@/hooks/web/usePermission';
  import { statuses as officialStatuses } from '../../official/model';
  const router = useRouter();
  const { hasPermission } = usePermission();
  const routeName = 'addons_webSearch_official';
  function officialLabel(row: Advertiser) {
    return officialStatuses[row.officialStatus || (row.official ? 'legacy' : 'none')];
  }
  function canNavigate() {
    return hasPermission(['/webSearch/official/list']) && router.hasRoute(routeName);
  }
  const initial = (): Advertiser => ({
    id: 0,
    brand: '',
    host: '',
    contactOwner: '',
    iconPath: '',
    official: false,
    status: 2,
    version: 0,
  });
  const form = ref(initial()),
    table = ref(),
    visible = ref(false),
    readonly = ref(false),
    saving = ref(false),
    message = useMessage(),
    dialog = useDialog(),
    go = useNavigation(),
    statuses = options('enabled');
  const columns = [
    col('广告主 ID', 'id'),
    col('品牌', 'brand', 160),
    col('官网主机', 'host', 195),
    {
      ...col('官网认证', 'officialStatus', 145),
      render: (row: Advertiser) =>
        canNavigate()
          ? h(
              NButton,
              {
                text: true,
                type: 'primary',
                onClick: () =>
                  canNavigate() &&
                  router.push({ name: routeName, query: { advertiserId: row.id } }),
              },
              () => officialLabel(row) + ' · 管理'
            )
          : officialLabel(row),
    },
    {
      ...col('认证到期 (UTC)', 'officialExpiresAt', 220),
      render: (row: Advertiser) => row.officialExpiresAt || '—',
    },
    col('图标素材', 'iconPath', 165),
    col('联系人归属', 'contactOwner', 150),
    dictCol('状态', 'status', 'enabled'),
    col('版本', 'version', 85),
  ];
  const actionColumn = actions<Advertiser>((r) => [
    ['详情', 'advertisers/view', () => open(r, true)],
    ['编辑', 'advertisers/edit', () => open(r)],
    ['关联计划', 'campaigns/list', () => go('campaigns', { advertiserId: r.id })],
    [Number(r.status) === 1 ? '停用' : '启用', 'advertisers/status', () => change(r)],
  ]);
  let request = 0;
  async function open(r?: Advertiser, view = false) {
    if (saving.value) return;
    const current = ++request;
    const value = r && can('advertisers/view') ? await View(r.id) : r || initial();
    if (current !== request) return;
    form.value = { ...value, status: Number(value.status) };
    readonly.value = view;
    visible.value = true;
  }
  function change(r: Advertiser) {
    const status = Number(r.status) === 1 ? 2 : 1;
    dialog.warning({
      title: `确认${status === 1 ? '启用' : '停用'}广告主`,
      content: `${r.brand}（${r.host}）的全部关联计划都会受影响。`,
      positiveText: '确认',
      negativeText: '取消',
      onPositiveClick: async () => {
        if (!can('advertisers/status')) return;
        await Status({ id: r.id, version: r.version, status });
        table.value?.reload();
        message.success('状态已更新');
      },
    });
  }
  async function save() {
    if (!can('advertisers/edit') || saving.value || readonly.value) return;
    const f = form.value;
    const host = f.host.trim().toLowerCase();
    if (!f.brand.trim() || !/^([a-z0-9-]+\.)+[a-z]{2,}$/i.test(host))
      return message.warning('请填写品牌和有效官网主机名');
    if (f.iconPath && !adImageSource(f.iconPath)) return message.error('请填写有效的图标地址');
    saving.value = true;
    try {
      const { id, contactOwner, iconPath, status, version } = f;
      await Edit({ id, contactOwner, iconPath, status, version, brand: f.brand.trim(), host });
      message.success('广告主已保存');
      visible.value = false;
      table.value?.reload();
    } finally {
      saving.value = false;
    }
  }
</script>
