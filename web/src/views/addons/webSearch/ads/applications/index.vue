<template>
  <AdTable
    ref="table"
    title="推广申请"
    page="applications"
    :request="List"
    :columns="columns"
    :action-column="actionColumn"
    :width="1580"
    ><template #intro
      ><n-p>申请仅用于商务跟进。转为草稿后仍需填写素材、审核并手动启用。</n-p></template
    ></AdTable
  >
  <n-modal
    :show="!!row"
    preset="card"
    :title="titles[op]"
    style="width: min(560px, 95vw)"
    :mask-closable="false"
    :closable="!saving"
    :close-on-esc="!saving"
    @update:show="close"
  >
    <template v-if="row"
      ><n-space vertical
        ><strong>#{{ row.id }} · {{ row.brand }}</strong
        ><n-text class="break-all">{{ row.website }}</n-text>
        <template v-if="op === 'view'"
          >回执 {{ row.receipt || '—' }} · {{ label('slot', row.slot) }} ·
          {{ label('application', row.status)
          }}<n-text>联系方式（脱敏） {{ row.contact || '已清除' }}</n-text
          ><n-text
            >负责人 ID {{ row.ownerId || '未分配' }} · 计划 ID {{ row.campaignId || '—' }}</n-text
          ></template
        >
        <template v-else-if="op === 'contact' && detail"
          ><n-alert type="warning">仅用于本次合作沟通，请勿转发。</n-alert
          ><n-descriptions :column="1" bordered
            ><n-descriptions-item label="联系方式">{{
              detail.contact || '已清除'
            }}</n-descriptions-item
            ><n-descriptions-item label="意向关键词">{{
              detail.keywords || '—'
            }}</n-descriptions-item
            ><n-descriptions-item label="需求">{{ detail.notes || '—' }}</n-descriptions-item
            ><n-descriptions-item label="跟进记录">{{
              detail.followUp || '—'
            }}</n-descriptions-item></n-descriptions
          ></template
        >
        <n-form v-else
          ><n-form-item v-if="op === 'claim'" label="负责人 ID（留空领取给自己）"
            ><n-input-number v-model:value="ownerId" :min="1" :precision="0" clearable
          /></n-form-item>
          <n-form-item v-if="op === 'convert'" label="已建立的广告主 ID" required
            ><n-input-number v-model:value="advertiserId" :min="1" :precision="0"
          /></n-form-item>
          <n-form-item v-if="op === 'follow' || op === 'close'" label="处理记录"
            ><n-input
              v-model:value="note"
              type="textarea"
              maxlength="1000"
              show-count
              placeholder="填写本次沟通结果或结案原因"
          /></n-form-item>
          <n-alert v-if="op === 'clear'" type="warning"
            >将永久清除联系方式、需求、关键词及跟进资料，无法恢复。</n-alert
          >
        </n-form></n-space
      ></template
    >
    <template #footer
      ><n-space justify="end"
        ><n-button :disabled="saving" @click="close">关闭</n-button
        ><n-button
          v-if="op !== 'view' && op !== 'contact'"
          :type="op === 'clear' ? 'error' : 'primary'"
          :loading="saving"
          @click="save"
          >确认{{ titles[op] }}</n-button
        ></n-space
      ></template
    >
  </n-modal>
</template>
<script setup lang="ts">
  import { ref, onDeactivated } from 'vue';
  import { useMessage } from 'naive-ui';
  import {
    List,
    View,
    Contact,
    Process,
    type Operation,
  } from '@/api/addons/webSearch/ads/applications';
  import type { Application, ApplicationContact } from '@/api/addons/webSearch/ads/types';
  import { actions, can, col, dictCol, label, useNavigation } from '../model';
  import AdTable from '../AdTable.vue';
  const titles = {
    view: '申请详情',
    contact: '查看联系方式',
    claim: '领取或分配',
    follow: '记录跟进',
    close: '结案',
    clear: '清除资料',
    convert: '转为草稿',
  };
  const columns = [
    col('编号', 'id', 80),
    col('企业或品牌', 'brand', 160),
    col('网站', 'website', 190),
    dictCol('意向位置', 'slot', 'slot'),
    col('联系方式', 'contact', 148),
    dictCol('状态', 'status', 'application'),
    { ...col('负责人 ID', 'ownerId'), render: (r: Application) => r.ownerId || '待分配' },
    { ...col('计划 ID', 'campaignId'), render: (r: Application) => r.campaignId || '—' },
    col('提交时间', 'createdAt', 176),
    col('更新时间', 'updatedAt', 176),
  ];
  const go = useNavigation(),
    table = ref(),
    message = useMessage();
  const row = ref<Application>(),
    op = ref<Operation | 'view' | 'contact'>('view'),
    detail = ref<ApplicationContact>(),
    ownerId = ref<number | null>(null),
    advertiserId = ref<number | null>(null),
    note = ref(''),
    saving = ref(false);
  const actionColumn = actions<Application>((r) => {
    const open = r.status === 'new' || r.status === 'following';
    return [
      ['详情', 'applications/view', () => show('view', r)],
      ['跟进', 'applications/follow', () => show('follow', r), open],
      ['查看联系方式', 'applications/contact', () => show('contact', r)],
      ['领取或分配', 'applications/claim', () => show('claim', r), open],
      ['转为草稿', 'applications/convert', () => show('convert', r), open],
      [
        '查看计划',
        'campaigns/list',
        () => go('campaigns', { campaignId: r.campaignId }),
        r.campaignId > 0,
      ],
      ['结案', 'applications/close', () => show('close', r), open],
      ['清除资料', 'applications/clear', () => show('clear', r)],
    ];
  });
  let serial = 0;
  function close() {
    serial++;
    row.value = undefined;
    detail.value = undefined;
    ownerId.value = null;
    advertiserId.value = null;
    note.value = '';
  }
  onDeactivated(close);
  async function show(action: typeof op.value, r: Application) {
    if (!can(`applications/${action}`) || saving.value) return;
    close();
    const current = serial;
    const item = action === 'view' ? await View(r.id) : r;
    const contact = action === 'contact' ? await Contact(r.id) : undefined;
    if (current !== serial) return;
    detail.value = contact;
    op.value = action;
    row.value = item;
  }
  async function save() {
    const action = op.value;
    if (
      !row.value ||
      saving.value ||
      action === 'view' ||
      action === 'contact' ||
      !can(`applications/${action}`)
    )
      return;
    if (action === 'convert' && !advertiserId.value) return message.warning('请选择广告主');
    if (action === 'follow' && !note.value.trim()) return message.warning('请填写跟进记录');
    saving.value = true;
    try {
      const result = await Process(action, {
        id: row.value.id,
        ownerId: ownerId.value || undefined,
        advertiserId: advertiserId.value || undefined,
        note: note.value.trim() || undefined,
      });
      message.success(result?.campaignId ? `已生成草稿 #${result.campaignId}` : '处理成功');
      close();
      table.value?.reload();
    } finally {
      saving.value = false;
    }
  }
</script>
