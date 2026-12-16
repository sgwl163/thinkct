<template>
  <AdTable
    ref="table"
    title="推广计划"
    page="campaigns"
    :request="List"
    :columns="columns"
    :action-column="actionColumn"
    :width="2020"
    ><template #intro
      ><n-p
        >审核通过后还需手动启用。档期按 UTC
        存储，列表按当前设备时间展示。预览与测试不会计入曝光和点击。</n-p
      ></template
    ><n-button v-if="can('campaigns/edit')" type="primary" @click="editor.open()"
      >新建计划</n-button
    ></AdTable
  >
  <Editor ref="editor" @saved="table.reload()" />
  <n-modal
    v-model:show="confirming"
    preset="card"
    :title="names[op]"
    :mask-closable="false"
    :closable="!saving"
    :close-on-esc="!saving"
    style="width: min(520px, 95vw)"
  >
    <n-space v-if="row" vertical
      ><strong>#{{ row.id }} · v{{ row.version }} · {{ row.title }}</strong
      ><n-text
        >{{ row.brand }} · {{ label('slot', row.slot) }} · {{ date(row.startAt) }} 至
        {{ date(row.endAt) }}</n-text
      ><n-text class="break-all">{{ row.url }}</n-text
      ><n-text>{{ row.description }}</n-text>
      <n-input
        v-if="op === 'reject'"
        v-model:value="reason"
        type="textarea"
        placeholder="填写驳回原因"
        maxlength="500"
        show-count
      />
      <n-checkbox v-if="op === 'approve'" v-model:checked="checked"
        >已复核广告主、素材、关键词、落地页和最终跳转主机</n-checkbox
      >
      <n-alert v-if="op === 'archive'" type="warning"
        >归档会停止展示并保留历史报表，不能再次启用。</n-alert
      > </n-space
    ><template #footer
      ><n-space justify="end"
        ><n-button :disabled="saving" @click="confirming = false">取消</n-button
        ><n-button
          :loading="saving"
          type="primary"
          :disabled="op === 'approve' && !checked"
          @click="save"
          >确认{{ names[op] }}</n-button
        ></n-space
      ></template
    ></n-modal
  >
  <n-modal
    v-model:show="previewing"
    preset="card"
    title="投放预览与关键词测试"
    style="width: min(760px, 96vw)"
    @after-leave="clearPreview"
    ><n-space vertical
      ><n-space
        ><n-radio-group :value="viewport" @update:value="switchViewport"
          ><n-radio-button value="desktop">电脑</n-radio-button
          ><n-radio-button value="mobile">手机</n-radio-button></n-radio-group
        ><n-input
          v-model:value="query"
          maxlength="200"
          placeholder="输入测试词查看排名"
          @update:value="clearPreview"
          @keyup.enter="run()"
        /><n-button v-if="can('campaigns/preview')" :loading="testing" @click="run('preview')"
          >预览</n-button
        ><n-button v-if="can('campaigns/explain')" :loading="testing" @click="run('explain')"
          >解释排序</n-button
        ></n-space
      >
      <n-alert
        v-if="result && (ad?.slot !== 'side' || viewport !== 'mobile')"
        :type="result.matched ? 'success' : 'info'"
        aria-live="polite"
      >
        <div>{{ result.reason }}</div>
        <div v-if="result.keywordReason && result.keywordReason !== result.reason">{{
          result.keywordReason
        }}</div>
        <div v-if="result.keyword" style="overflow-wrap: anywhere">
          {{ result.mode === 'exact' ? '精确匹配' : '短语匹配' }}「{{ result.keyword }}」 ·
          关键词优先级 {{ result.keywordPriority }} · 计划优先级 {{ result.campaignPriority }}
        </div>
        <div v-if="result.rank > 0"
          >同广告位候选第 {{ result.rank }} 位，共 {{ result.candidateCount }} 个计划</div
        >
      </n-alert>
      <template v-if="ad">
        <n-alert v-if="ad.slot === 'side' && viewport === 'mobile'" type="info"
          >手机端不展示右栏广告。</n-alert
        >
        <n-card
          v-else
          :style="{
            maxWidth: ad.slot === 'side' || viewport === 'mobile' ? '340px' : '100%',
            overflowWrap: 'anywhere',
          }"
          ><n-space align="center"
            ><n-tag size="small">广告</n-tag
            ><img
              v-if="mediaUrl(ad.icon)"
              :src="mediaUrl(ad.icon)"
              alt=""
              width="22"
              height="22"
              @error="hideImage"
            />{{ ad.brand }}<n-tag v-if="ad.official" size="small" type="info">官网</n-tag
            >{{ ad.host }}</n-space
          ><n-h3>{{ ad.title }}</n-h3
          ><img
            v-if="ad.slot === 'side' && mediaUrl(ad.image)"
            :src="mediaUrl(ad.image)"
            alt=""
            style="width: 100%; max-height: 210px; object-fit: contain"
            @error="hideImage"
          /><n-p>{{ ad.description }}</n-p
          ><n-text depth="3">{{ ad.url }}</n-text></n-card
        ></template
      >
    </n-space></n-modal
  >
</template>
<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { List, Preview, Process, type Operation } from '@/api/addons/webSearch/ads/campaigns';
  import type { AdPreview, Campaign } from '@/api/addons/webSearch/ads/types';
  import { actions, can, col, dictCol, label, mediaUrl, useNavigation } from '../model';
  import AdTable from '../AdTable.vue';
  import Editor from './edit.vue';
  const names = {
    copy: '复制为草稿',
    submit: '提交审核',
    approve: '审核通过',
    reject: '驳回',
    pause: '暂停',
    resume: '启用',
    archive: '归档',
  };
  const table = ref(),
    editor = ref(),
    row = ref<Campaign>(),
    saving = ref(false),
    checked = ref(false),
    confirming = ref(false),
    op = ref<Operation>('submit'),
    reason = ref(''),
    message = useMessage(),
    go = useNavigation();
  function date(raw: string) {
    const time = Date.parse(raw);
    return Number.isFinite(time) ? new Date(time).toLocaleString() : '—';
  }
  const columns = [
    col('计划 ID', 'id', 90),
    col('广告主 ID', 'advertiserId'),
    col('品牌', 'brand'),
    col('计划标题', 'title', 200),
    dictCol('广告位', 'slot', 'slot'),
    dictCol('审核状态', 'status', 'campaign'),
    { ...col('手动启用', 'enabled'), render: (r: Campaign) => (r.enabled ? '已启用' : '未启用') },
    col('版本', 'version', 75),
    col('优先级', 'priority', 88),
    { ...col('开始时间', 'startAt', 192), render: (r: Campaign) => date(r.startAt) },
    { ...col('结束时间', 'endAt', 192), render: (r: Campaign) => date(r.endAt) },
    col('驳回原因', 'reason', 160),
    col('审核人 ID', 'reviewerId'),
    { ...col('审核时间', 'reviewedAt', 192), render: (r: Campaign) => date(r.reviewedAt) },
  ];
  const actionColumn = actions<Campaign>((r) => {
    const pending = r.status === 'pending',
      approved = r.status === 'approved',
      archived = r.status === 'archived';
    return [
      ['详情', 'campaigns/view', () => editor.value.open(r, true)],
      ['通过', 'campaigns/approve', () => confirm('approve', r), pending],
      ['驳回', 'campaigns/reject', () => confirm('reject', r), pending],
      ['编辑', 'campaigns/edit', () => editor.value.open(r), !archived && !pending],
      ['启用', 'campaigns/resume', () => confirm('resume', r), approved && !r.enabled],
      ['暂停', 'campaigns/pause', () => confirm('pause', r), approved && r.enabled],
      [
        '提交审核',
        'campaigns/submit',
        () => confirm('submit', r),
        r.status === 'draft' || r.status === 'rejected',
      ],
      ['预览', 'campaigns/preview', () => show(r)],
      ['测试词解释', 'campaigns/explain', () => show(r)],
      [
        '推广关键词',
        'keywords/list',
        () => go('keywords', { campaignId: r.id, version: r.version }),
      ],
      ['复制为草稿', 'campaigns/copy', () => confirm('copy', r)],
      ['归档', 'campaigns/archive', () => confirm('archive', r), !archived],
    ];
  });
  function confirm(action: Operation, r: Campaign) {
    op.value = action;
    row.value = r;
    checked.value = false;
    reason.value = '';
    confirming.value = true;
  }
  async function save() {
    if (!row.value || saving.value || !can(`campaigns/${op.value}`)) return;
    if (op.value === 'reject' && !reason.value.trim()) return message.warning('请填写驳回原因');
    if (op.value === 'approve' && !checked.value) return;
    saving.value = true;
    try {
      const data = await Process(op.value, {
        id: row.value.id,
        version: row.value.version,
        reason: reason.value.trim() || undefined,
      });
      message.success(op.value === 'copy' && data?.id ? `已生成草稿 #${data.id}` : '计划已更新');
      confirming.value = false;
      table.value?.reload();
    } finally {
      saving.value = false;
    }
  }
  const previewing = ref(false),
    testing = ref(false),
    viewport = ref<'desktop' | 'mobile'>('desktop'),
    query = ref(''),
    result = ref<AdPreview>(),
    ad = computed(() => result.value?.ad);
  let serial = 0;
  function clearPreview() {
    serial++;
    result.value = undefined;
    testing.value = false;
  }
  function switchViewport(value: 'desktop' | 'mobile') {
    viewport.value = value;
    clearPreview();
    if (can('campaigns/preview') || query.value.trim()) void run();
  }
  function hideImage(event: Event) {
    (event.target as HTMLImageElement).hidden = true;
  }
  function show(r: Campaign) {
    clearPreview();
    row.value = r;
    query.value = '';
    viewport.value = 'desktop';
    previewing.value = true;
    if (can('campaigns/preview')) void run('preview');
  }
  async function run(
    action: 'preview' | 'explain' = can('campaigns/preview') ? 'preview' : 'explain'
  ) {
    if (!row.value || testing.value || !can(`campaigns/${action}`)) return;
    if (action === 'explain' && !query.value.trim()) return message.warning('请输入测试词');
    clearPreview();
    const current = serial;
    testing.value = true;
    try {
      const response = await Preview(action, {
        id: row.value.id,
        viewport: viewport.value,
        query: query.value.trim(),
      });
      if (current === serial) result.value = response;
    } finally {
      if (current === serial) testing.value = false;
    }
  }
</script>
