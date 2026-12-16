<template>
  <AdTable
    title="推广关键词"
    ref="table"
    page="keywords"
    :request="List"
    :columns="columns"
    :action-column="actionColumn"
    :width="2580"
    ><template #intro
      ><n-p
        >命中按广告位内候选计划统计，每次只归属最佳命中词。首位率为候选第一次数除以命中次数。自然首页均位仅计算目标主机出现的记录。</n-p
      ></template
    ><n-button v-if="can('keywords/edit')" type="primary" @click="open()">新增关键词</n-button
    ><n-button v-if="can('keywords/edit')" @click="open(undefined, true)"
      >批量新增</n-button
    ></AdTable
  >
  <n-modal
    v-model:show="visible"
    preset="card"
    :title="batch ? '批量新增关键词' : form.id ? '修改关键词' : '新增关键词'"
    :mask-closable="false"
    style="width: min(680px, 96vw)"
    ><n-space vertical
      ><n-space
        ><n-form-item label="关联计划 ID"
          ><n-input-number
            v-model:value="campaignId"
            :disabled="!!form.id"
            :min="1"
            :precision="0" /></n-form-item
        ><n-form-item label="计划当前版本"
          ><n-input-number
            v-model:value="version"
            :disabled="!!form.id"
            :min="1"
            :precision="0" /></n-form-item></n-space
      ><template v-if="batch">
        <n-input
          v-model:value="lines"
          type="textarea"
          placeholder="每行一个关键词，统一设置匹配方式、优先级和否定选项"
          :rows="6"
          :maxlength="15000"
        />
        <n-text
          >本批 {{ words.length }} 个不同词，已忽略
          {{ entries.length - words.length }} 个重复词。每个计划合计最多 100
          个词。与已有词设置重复时整批不保存。</n-text
        >
      </template>
      <n-text>匹配方式、优先级与否定设置</n-text><KeyFields v-model="form" :batch="batch" /><n-alert
        type="warning"
        >修改会产生新计划版本，需要重新提交审核。</n-alert
      ></n-space
    ><template #footer
      ><n-space justify="end"
        ><n-button @click="visible = false">取消</n-button
        ><n-button type="primary" :loading="saving" @click="save">保存</n-button></n-space
      ></template
    ></n-modal
  >
</template>
<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { useRoute, useRouter } from 'vue-router';
  import AdTable from '../AdTable.vue';
  import KeyFields from '../KeyFields.vue';
  import { actions, col, can, metrics, dictCol, useNavigation } from '../model';
  import { List, Edit, Append, Delete } from '@/api/addons/webSearch/ads/keywords';
  import type { KeywordRow, CampaignKeyword } from '@/api/addons/webSearch/ads/types';
  const columns = [
    col('词条 ID', 'id', 90),
    col('关键词', 'text', 170),
    dictCol('计划状态', 'status', 'campaign'),
    col('优先级', 'priority', 90),
    ...metrics,
  ];
  const message = useMessage(),
    dialog = useDialog(),
    go = useNavigation(),
    route = useRoute(),
    router = useRouter();
  function refresh({ id, version }: { id: number; version: number }) {
    if (
      Number(route.query.campaignId) === id &&
      route.query.version &&
      route.name === 'addons_webSearch_ads/keywords'
    ) {
      return router.replace({ query: { ...route.query, version: String(version) } });
    }
    table.value?.reloadKeywords(id, version);
  }
  const table = ref(),
    visible = ref(false),
    saving = ref(false),
    version = ref<number | null>(null),
    campaignId = ref<number | null>(null),
    form = ref<CampaignKeyword>({ text: '', negative: false, mode: 'exact', priority: 0 });
  const actionColumn = actions<KeywordRow>((r) => [
    ['编辑', 'keywords/edit', () => open(r), r.status !== 'archived'],
    [
      '排名趋势',
      'reports/list',
      () => go('reports', { keywordId: r.id, campaignId: r.campaignId, version: r.version }),
    ],
    ['删除', 'keywords/delete', () => remove(r), r.status !== 'archived'],
  ]);
  const batch = ref(false),
    lines = ref('');
  const entries = computed(() =>
    lines.value
      .split('\n')
      .map((line) =>
        line
          .replace(/[！-～]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 0xfee0))
          .trim()
          .replace(/\s+/g, ' ')
          .toLowerCase()
      )
      .filter(Boolean)
  );
  const words = computed(() => [...new Set(entries.value)]);
  function open(r?: KeywordRow, bulk = false) {
    batch.value = bulk;
    lines.value = '';
    campaignId.value = r?.campaignId || Number(route.query.campaignId) || null;
    version.value = r?.version || Number(route.query.version) || null;
    form.value = {
      id: r?.id,
      text: r?.text ?? '',
      negative: r?.negative ?? false,
      mode: r?.mode ?? 'exact',
      priority: r?.priority ?? 0,
    };
    visible.value = true;
  }
  async function save() {
    if (!can('keywords/edit') || saving.value) return;
    if (
      !campaignId.value ||
      !version.value ||
      (!batch.value && !form.value.text.trim()) ||
      form.value.priority == null
    )
      return message.warning('请填写计划、版本、词条及优先级');
    if (
      batch.value &&
      (!words.value.length ||
        words.value.length > 100 ||
        words.value.some((text) => Array.from(text).length > 100 || /[<>]/.test(text)))
    )
      return message.warning('请输入 1 至 100 个有效词，每词最多 100 字，不可含尖括号');
    saving.value = true;
    try {
      const result = batch.value
        ? await Append({
            campaignId: campaignId.value,
            version: version.value,
            keywords: words.value.map((text) => ({ ...form.value, text })),
          })
        : await Edit({
            ...form.value,
            text: form.value.text.trim(),
            campaignId: campaignId.value,
            version: version.value,
          });
      message.success(`已保存至版本 ${result.version}，请重新送审`);
      visible.value = false;
      await refresh(result);
    } finally {
      saving.value = false;
    }
  }
  function remove(r: KeywordRow) {
    dialog.warning({
      title: '删除关键词',
      content: `确认从计划 #${r.campaignId} 移除「${r.text}」？修改后需要重新审核。`,
      positiveText: '删除',
      negativeText: '取消',
      onPositiveClick: async () => {
        if (!can('keywords/delete')) return;
        const result = await Delete({ ids: [r.id], campaignId: r.campaignId, version: r.version });
        await refresh(result);
        message.success('已删除');
      },
    });
  }
</script>
