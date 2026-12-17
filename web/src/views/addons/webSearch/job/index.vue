<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="抓取任务">
        查看站点抓取进度；重抓会按站点当前规则从起始 URL 创建新任务，保留原任务记录和已有索引。
      </n-card>
    </div>
    <n-card :bordered="false" class="proCard">
      <template #header-extra><n-button @click="refreshAdminData()">刷新状态</n-button></template>
      <n-data-table
        v-if="canStats"
        class="mb-4"
        :columns="statsColumns"
        :data="stats?.list || []"
        :loading="loadingStats"
        :row-key="(row) => row.siteId"
      />
      <BasicForm
        @register="register"
        @submit="applyFilter"
        @reset="applyFilter"
        @keyup.enter="submit()"
      />
      <BasicTable
        v-if="canList"
        ref="actionRef"
        :columns="columns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :action-column="actionColumn"
        :scroll-x="1300"
        :resize-height-offset="-10000"
      />
      <section
        v-if="canImageStats"
        id="image-stats-panel"
        aria-labelledby="image-stats-heading"
        class="mt-4"
      >
        <n-divider><h2 id="image-stats-heading">图片抓取统计</h2></n-divider>
        <form class="image-stats-controls" @submit.prevent="selectImageJob(draftJobId)">
          <label for="image-stats-job-id">统计任务 ID</label>
          <n-input-number
            v-model:value="draftJobId"
            :min="1"
            :max="Number.MAX_SAFE_INTEGER"
            :validator="Number.isSafeInteger"
            :input-props="{ id: 'image-stats-job-id' }"
            placeholder="输入任务 ID"
            :show-button="false"
          />
          <n-button attr-type="submit" :disabled="draftJobId === null">查看任务</n-button>
          <n-button :aria-pressed="imageJobId === undefined" @click="selectImageJob(null)">
            自动选择
          </n-button>
        </form>
        <p class="mt-2">
          {{ imageJobId === undefined ? '自动选择任务' : `指定任务 #${imageJobId}` }}
          · {{ siteId === undefined ? '全部站点' : `站点 #${siteId}` }}
        </p>
        <n-alert v-if="imageStatsError" type="error" class="mt-3" role="alert">
          图片抓取统计加载失败：{{ imageStatsError }}
          <n-button size="small" @click="refreshImageStats()">重试</n-button>
        </n-alert>
        <p v-if="loadingImageStats && !imageStats" role="status" class="mt-3">
          正在加载图片抓取统计…
        </p>
        <n-empty
          v-else-if="imageStats && !imageSelection"
          :description="
            imageJobId === undefined ? '当前站点范围内暂无抓取任务' : '当前站点范围内未找到指定任务'
          "
          class="mt-3"
        />
        <template v-if="imageSelection">
          <p role="status" class="mt-3">
            任务 #{{ imageSelection.jobId }} · 站点 #{{ imageSelection.siteId }} · 状态：{{
              jobStatusLabel(imageSelection.status)
            }}
          </p>
          <p class="mt-1">
            更新时间：<time v-if="imageStats?.updatedAt" :datetime="imageStats.updatedAt">{{
              imageUpdatedAt
            }}</time
            ><template v-else>未知</template>
            <template v-if="imagePollingActive"> · 每 10 秒自动刷新</template>
          </p>
          <div class="image-stat-cards mt-3" :aria-busy="loadingImageStats">
            <n-card v-for="metric in imageHeadlineMetrics" :key="metric.key" size="small">
              <n-statistic :label="metric.label" :value="imageCount(metric.key)" />
            </n-card>
          </div>
          <p class="mt-3">{{ imageCoverageText }}</p>
          <div v-for="group in imageMetricGroups" :key="group.id" class="mt-3">
            <h3 :id="group.id">{{ group.label }}</h3>
            <div role="group" :aria-labelledby="group.id" class="image-stats-controls mt-2">
              <template v-for="metric in group.metrics" :key="metric.key">
                <n-button
                  v-if="canURLs && metric.bucket"
                  size="small"
                  :type="imageBucket === metric.bucket ? 'primary' : 'default'"
                  :aria-pressed="imageBucket === metric.bucket"
                  aria-controls="job-url-results"
                  :disabled="imageCount(metric.key) === '未知'"
                  @click="setImageBucket(imageBucket === metric.bucket ? undefined : metric.bucket)"
                  >{{ metric.label }}：{{ imageCount(metric.key) }}</n-button
                >
                <span v-else>{{ metric.label }}：{{ imageCount(metric.key) }}</span>
              </template>
            </div>
          </div>
        </template>
      </section>
      <template v-if="canURLs">
        <n-divider><h2 id="job-urls-heading">抓取 URL 结果</h2></n-divider>
        <section id="job-url-results" aria-labelledby="job-urls-heading">
          <div class="image-stats-controls mb-3">
            <p role="status">{{ urlScopeText }}</p>
            <n-button v-if="imageBucketLabel" size="small" @click="setImageBucket(undefined)">
              清除图片筛选
            </n-button>
          </div>
          <n-data-table
            :columns="urlColumns"
            :data="urls?.list || []"
            :loading="loadingURLs || resolvingImageSelection"
            :row-key="(row) => row.id"
            :scroll-x="canImageStats ? 1740 : 1400"
          />
          <n-pagination
            v-model:page="urlPage"
            :page-size="pageSize"
            :item-count="urls?.totalCount || 0"
            class="mt-4 justify-end"
          />
        </section>
      </template>
      <template v-if="canFailures">
        <n-divider>可重试失败链接</n-divider>
        <p v-if="canImageStats" class="mb-3">{{ resultScopeText }}</p>
        <n-data-table
          :columns="failedColumns"
          :data="failures?.list || []"
          :loading="loadingFailures || resolvingImageSelection"
          :row-key="(row) => row.id"
          :scroll-x="1200"
        />
        <n-pagination
          v-model:page="failurePage"
          :page-size="pageSize"
          :item-count="failures?.totalCount || 0"
          class="mt-4 justify-end"
        />
      </template>
    </n-card>
    <URLDetailDrawer v-if="canDetail" v-model:id="detailId" />
  </div>
</template>

<script lang="ts" setup>
  import {
    computed,
    h,
    onActivated,
    onDeactivated,
    onScopeDispose,
    reactive,
    ref,
    watch,
  } from 'vue';
  import { NButton, useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useDictStore } from '@/store/modules/dict';
  import { formatToDateTime } from '@/utils/dateUtil';
  import {
    List,
    Retry,
    FailedURLs,
    RetryURL,
    URLs,
    Stats,
    ImageStats,
    type CrawlJob,
    type FrontierRow,
    type ImageBucket,
    type ImageStatsSummary,
    type PageParams,
  } from '@/api/addons/webSearch/job';
  import URLDetailDrawer from './URLDetailDrawer.vue';
  import { useJobQuery } from './useJobQuery';

  const message = useMessage();
  const dialog = useDialog();
  const dict = useDictStore();
  dict.loadOptions(['WebSearchJobStatus', 'WebSearchFrontierStatus', 'sys_normal_disable']);
  const { hasPermission } = usePermission();
  const canList = computed(() => hasPermission(['/webSearch/job/list']));
  const canStats = computed(() => hasPermission(['/webSearch/job/stats']));
  const canImageStats = computed(() => hasPermission(['/webSearch/job/image-stats']));
  const canURLs = computed(() => hasPermission(['/webSearch/job/urls']));
  const canFailures = computed(() => hasPermission(['/webSearch/job/failed-urls']));
  const canDetail = computed(() => hasPermission(['/webSearch/job/url-detail']));
  const actionRef = ref();
  const siteId = ref<number>();
  const detailId = ref<number>();
  const pageSize = 10;
  const urlPage = ref(1);
  const failurePage = ref(1);
  const draftJobId = ref<number | null>(null);
  const imageJobId = ref<number>();
  const imageBucket = ref<ImageBucket>();
  const pageActive = ref(true);
  onActivated(() => (pageActive.value = true));
  onDeactivated(() => (pageActive.value = false));

  const imageScope = computed(() =>
    canImageStats.value && pageActive.value
      ? { siteId: siteId.value, jobId: imageJobId.value }
      : undefined
  );
  let imageRequest: AbortController | undefined;
  watch(imageScope, () => imageRequest?.abort(), { flush: 'sync' });
  onScopeDispose(() => imageRequest?.abort());
  const {
    data: imageResult,
    loading: loadingImageStats,
    error: imageStatsError,
    reload: loadImageStats,
  } = useJobQuery(
    () => imageScope.value,
    async (scope) => {
      const controller = new AbortController();
      imageRequest = controller;
      try {
        return { scope, result: await ImageStats(scope, controller.signal) };
      } finally {
        if (imageRequest === controller) imageRequest = undefined;
      }
    },
    true
  );
  // Keep the cards during a refresh, but never display a different scope's result.
  const imageStats = computed(() =>
    imageResult.value?.scope === imageScope.value ? imageResult.value?.result : undefined
  );
  const imageSelection = computed(() => imageStats.value?.selection);
  const imageSummary = computed(() => imageStats.value?.summary);
  const imageUpdatedAt = computed(() => {
    const value = imageStats.value?.updatedAt;
    return value && !Number.isNaN(Date.parse(value)) ? formatToDateTime(value) : value;
  });
  const hasImageCoverage = computed(
    () =>
      !!imageSummary.value &&
      (imageSummary.value.coverageComplete || imageSummary.value.coveragePages > 0)
  );
  const imageCoverageText = computed(() => {
    const summary = imageSummary.value;
    if (!summary) return '未返回图片统计。';
    if (!hasImageCoverage.value) return '此历史任务没有图片快照；图片数量未知。';
    return summary.coverageComplete
      ? `已记录 ${summary.coveragePages} 个 URL 快照。`
      : `此历史任务仅记录了 ${summary.coveragePages} 个 URL 快照；图片数量仅反映已记录的数据。`;
  });
  type ImageMetricKey = Exclude<keyof ImageStatsSummary, 'coverageComplete' | 'coveragePages'>;
  const imageHeadlineMetrics: { key: ImageMetricKey; label: string }[] = [
    { key: 'processedPages', label: '已处理页面' },
    { key: 'candidates', label: '候选图片' },
    { key: 'inserted', label: '已写入图片' },
    { key: 'filtered', label: '已过滤图片' },
  ];
  const imageFilterMetrics = [
    { key: 'scopeFiltered', label: '范围限制', bucket: 'scope' },
    { key: 'robotsFiltered', label: 'robots 规则', bucket: 'robots' },
    { key: 'qualityFiltered', label: '质量规则', bucket: 'quality' },
    { key: 'limitFiltered', label: '数量上限', bucket: 'limit' },
    { key: 'directiveFiltered', label: '页面指令', bucket: 'directive' },
  ] as const;
  const imageMetricGroups: {
    id: string;
    label: string;
    metrics: readonly { key: ImageMetricKey; label: string; bucket?: ImageBucket }[];
  }[] = [
    { id: 'image-filter-reasons', label: '过滤原因', metrics: imageFilterMetrics },
    {
      id: 'other-image-outcomes',
      label: '重复图片与策略异常',
      metrics: [
        { key: 'duplicates', label: '重复图片', bucket: 'duplicates' },
        { key: 'policyErrorPages', label: '策略错误页', bucket: 'policyError' },
        { key: 'policyRetryPages', label: '策略重试页' },
      ],
    },
  ];
  function imageCount(key: ImageMetricKey) {
    if (
      key === 'processedPages' ||
      key === 'policyErrorPages' ||
      key === 'policyRetryPages' ||
      hasImageCoverage.value
    ) {
      return imageSummary.value?.[key] ?? '未知';
    }
    return '未知';
  }

  const selectedJobId = computed(() => imageSelection.value?.jobId);
  const selectedSiteId = computed(() => imageSelection.value?.siteId);
  const resolvingImageSelection = computed(() => loadingImageStats.value && !imageStats.value);
  const imageSelectionResolved = computed(
    () => !canImageStats.value || imageStats.value !== undefined
  );
  const resultScope = computed(() =>
    imageSelectionResolved.value
      ? { siteId: selectedSiteId.value ?? siteId.value, jobId: selectedJobId.value }
      : undefined
  );
  const resultScopeText = computed(() => {
    if (selectedJobId.value !== undefined)
      return `任务 #${selectedJobId.value} · 站点 #${selectedSiteId.value}`;
    if (!imageSelectionResolved.value)
      return imageStatsError.value ? '无法确定任务范围' : '正在确定任务范围…';
    return siteId.value === undefined ? '全部站点 · 所有任务' : `站点 #${siteId.value} · 所有任务`;
  });
  const imageBucketLabel = computed(() => {
    if (!imageBucket.value || !imageSelection.value) return undefined;
    return imageMetricGroups
      .flatMap((group) => group.metrics)
      .find((metric) => metric.bucket === imageBucket.value)?.label;
  });
  const urlScopeText = computed(() =>
    imageBucketLabel.value
      ? `${resultScopeText.value} · 图片筛选：${imageBucketLabel.value}`
      : resultScopeText.value
  );
  function setImageBucket(bucket: ImageBucket | undefined) {
    if (bucket !== undefined && (!canURLs.value || selectedJobId.value === undefined)) return;
    imageBucket.value = bucket;
    urlPage.value = 1;
  }
  function resetTaskResults() {
    setImageBucket(undefined);
    failurePage.value = 1;
    detailId.value = undefined;
  }
  watch([selectedJobId, selectedSiteId], resetTaskResults);
  watch(canURLs, (allowed) => {
    if (!allowed) setImageBucket(undefined);
  });
  function selectImageJob(jobId: number | null) {
    if (!canImageStats.value || (jobId !== null && (!Number.isSafeInteger(jobId) || jobId < 1)))
      return;
    draftJobId.value = jobId;
    const next = jobId ?? undefined;
    if (next === imageJobId.value) refreshImageStats();
    else {
      resetTaskResults();
      imageJobId.value = next;
    }
  }

  const {
    data: stats,
    loading: loadingStats,
    reload: loadStats,
  } = useJobQuery(() => (canStats.value ? { siteId: siteId.value } : undefined), Stats);
  const {
    data: urls,
    loading: loadingURLs,
    reload: loadURLs,
  } = useJobQuery(
    () =>
      canURLs.value && resultScope.value
        ? {
            ...resultScope.value,
            imageBucket: resultScope.value.jobId === undefined ? undefined : imageBucket.value,
            page: urlPage.value,
            pageSize,
          }
        : undefined,
    URLs
  );
  const {
    data: failures,
    loading: loadingFailures,
    reload: loadFailures,
  } = useJobQuery(
    () =>
      canFailures.value && resultScope.value
        ? { ...resultScope.value, page: failurePage.value, pageSize }
        : undefined,
    FailedURLs
  );

  const imagePollingActive = computed(() => {
    const status = imageSelection.value?.status;
    return (
      imageScope.value !== undefined &&
      !imageStatsError.value &&
      (status === 'queued' || status === 'running')
    );
  });
  function refreshImageStats() {
    if (imageScope.value && !loadingImageStats.value) loadImageStats();
  }
  watch([imagePollingActive, loadingImageStats, imageScope], ([active, loading], _, onCleanup) => {
    if (!active || loading) return;
    const timer = setTimeout(refreshImageStats, 10_000);
    onCleanup(() => clearTimeout(timer));
  });
  const statsColumns = [
    { title: '站点 ID', key: 'siteId' },
    { title: '待处理', key: 'pending' },
    { title: '抓取中', key: 'leased' },
    { title: '抓取完成', key: 'done' },
    { title: '等待重试', key: 'retry' },
    { title: '已排除或终止', key: 'excluded' },
    { title: '其中可重试失败', key: 'failed' },
  ];
  function jobStatusLabel(status: string) {
    return dict.getLabel('WebSearchJobStatus', status) || status || '未知';
  }
  const columns = [
    {
      title: '任务 ID',
      key: 'id',
      width: 90,
      render: (row: CrawlJob) =>
        canImageStats.value
          ? h(
              NButton,
              {
                text: true,
                type: 'primary',
                'aria-label': `查看任务 #${row.id} 的图片抓取统计`,
                'aria-controls': 'image-stats-panel',
                onClick: () => selectImageJob(row.id),
              },
              () => row.id
            )
          : row.id,
    },
    { title: '站点 ID', key: 'siteId', width: 100 },
    {
      title: '任务状态',
      key: 'status',
      width: 180,
      render: (row: CrawlJob) => jobStatusLabel(row.status),
    },
    { title: '已处理', key: 'processedCount', width: 100 },
    { title: '已索引', key: 'indexedCount', width: 100 },
    { title: '失败数', key: 'failedCount', width: 100 },
    {
      title: '创建时间',
      key: 'createdAt',
      width: 190,
      render: (row: CrawlJob) => row.createdAt || '—',
    },
    {
      title: '结束时间',
      key: 'finishedAt',
      width: 190,
      render: (row: CrawlJob) => row.finishedAt || '—',
    },
    {
      title: '最近错误',
      key: 'lastError',
      width: 300,
      ellipsis: { tooltip: true },
      render: (row: CrawlJob) => row.lastError || '—',
    },
  ];
  const urlBaseColumns = [
    {
      title: '站点 / 任务',
      key: 'siteJob',
      render: (row: FrontierRow) => `${row.siteId} / ${row.jobId}`,
      width: 120,
    },
    { title: '请求 URL', key: 'url', ellipsis: { tooltip: true }, width: 360 },
  ];
  function urlActions(failed: boolean) {
    return {
      title: '操作',
      key: 'action',
      fixed: 'right' as const,
      width: failed ? 180 : 90,
      render: (row: FrontierRow) =>
        h(TableAction as any, {
          actions: [
            {
              label: '详情',
              auth: ['/webSearch/job/url-detail'],
              onClick: () => (detailId.value = row.id),
            },
            {
              label: '单独重试',
              auth: ['/webSearch/job/retry-url'],
              ifShow: () => failed,
              onClick: () => retrySingleURL(row),
            },
          ],
        }),
    };
  }
  function renderURLImageStats(row: FrontierRow) {
    const snapshot = row.imageStats;
    const reasons = snapshot
      ? imageFilterMetrics.flatMap(({ key, label }) => {
          const count = snapshot[key];
          return count > 0 ? [`${label} ${count}`] : [];
        })
      : [];
    return h('div', [
      h(
        'div',
        snapshot
          ? `候选 ${snapshot.candidates} · 写入 ${snapshot.inserted} · 过滤 ${snapshot.filtered} · 重复 ${snapshot.duplicates}`
          : '图片快照未知'
      ),
      reasons.length ? h('div', reasons.join(' · ')) : null,
      row.imagePolicyError ? h('div', '图片策略错误') : null,
    ]);
  }
  const urlColumns = computed(() => [
    ...urlBaseColumns,
    {
      title: '抓取状态',
      key: 'status',
      render: (row: FrontierRow) =>
        dict.getLabel('WebSearchFrontierStatus', row.status) || `状态 ${row.status}`,
      width: 130,
    },
    {
      title: '当前匹配文档标题',
      key: 'title',
      ellipsis: { tooltip: true },
      width: 240,
      render: (row: FrontierRow) => row.title || '—',
    },
    {
      title: '最近错误或排除原因',
      key: 'lastError',
      ellipsis: { tooltip: true },
      width: 320,
      render: (row: FrontierRow) => row.lastError || '—',
    },
    ...(canImageStats.value
      ? [{ title: '图片抓取快照', key: 'imageStats', width: 340, render: renderURLImageStats }]
      : []),
    urlActions(false),
  ]);
  const failedColumns = [
    ...urlBaseColumns,
    { title: '尝试次数', key: 'attempts', width: 100 },
    { title: '失败原因', key: 'lastError', ellipsis: { tooltip: true }, width: 320 },
    urlActions(true),
  ];
  const submitting = reactive(new Set<number>());
  const retryable = ['completed', 'completed_with_errors', 'failed', 'cancelled'];
  const actionColumn = reactive({
    width: 110,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(row: CrawlJob) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: submitting.has(row.id) ? '提交中...' : '重新抓取',
            disabled: submitting.has(row.id),
            auth: ['/webSearch/job/retry'],
            ifShow: () => retryable.includes(row.status),
            onClick: () => retryJob(row),
          },
        ],
      });
    },
  });
  const [register, { submit }] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas: [
      {
        field: 'siteId',
        component: 'NInputNumber',
        label: '站点 ID',
        componentProps: { min: 1, precision: 0, placeholder: '按站点筛选', clearable: true },
      },
    ],
  });

  let latestList: ReturnType<typeof List>;
  async function loadDataTable(page: PageParams) {
    if (!canList.value) return { ...page, list: [], pageCount: 0, totalCount: 0 };
    // BasicTable applies every resolved request, so superseded calls must follow the latest one.
    const pending: ReturnType<typeof List> = List({ ...page, siteId: siteId.value }).then(
      (result) => (pending === latestList ? result : latestList),
      (error) => {
        if (pending !== latestList) return latestList;
        throw error;
      }
    );
    latestList = pending;
    return pending;
  }
  function refreshAdminData(reset = false) {
    if (reset) {
      urlPage.value = 1;
      failurePage.value = 1;
    }
    actionRef.value?.reload(reset ? { page: 1 } : undefined);
    loadStats();
    loadFailures();
    loadURLs();
    refreshImageStats();
  }
  function applyFilter(values: { siteId?: number }) {
    const next = values.siteId || undefined;
    if (next !== siteId.value) {
      siteId.value = next;
      imageJobId.value = undefined;
      draftJobId.value = null;
      resetTaskResults();
    }
    detailId.value = undefined;
    refreshAdminData(true);
  }
  function retrySingleURL(row: FrontierRow) {
    dialog.warning({
      title: '单独重试失败链接',
      content: `为该 URL 创建一个仅含此链接的新任务？\n${row.url}`,
      positiveText: '创建任务',
      negativeText: '取消',
      onPositiveClick: async () => {
        if (!hasPermission(['/webSearch/job/retry-url'])) return;
        const result = await RetryURL({ id: row.id });
        message.success(`已创建单链接重试任务 #${result.jobId}`);
        refreshAdminData(true);
      },
    });
  }
  async function retryJob(job: CrawlJob) {
    if (!hasPermission(['/webSearch/job/retry']) || submitting.has(job.id)) return;
    submitting.add(job.id);
    try {
      const { jobId } = await Retry({ id: job.id });
      message.success(`已创建重抓任务 #${jobId}，原任务 #${job.id} 已保留`);
      refreshAdminData(true);
    } finally {
      submitting.delete(job.id);
    }
  }
</script>

<style scoped>
  .image-stat-cards {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 170px), 1fr));
    gap: 12px;
  }

  .image-stats-controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
  }

  .image-stats-controls .n-input-number {
    width: min(100%, 12rem);
  }
</style>
