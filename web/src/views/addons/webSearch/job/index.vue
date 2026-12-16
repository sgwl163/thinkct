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
      <template v-if="canURLs">
        <n-divider>抓取 URL 结果</n-divider>
        <n-data-table
          :columns="urlColumns"
          :data="urls?.list || []"
          :loading="loadingURLs"
          :row-key="(row) => row.id"
          :scroll-x="1400"
        />
        <n-pagination
          v-model:page="urlPage"
          :page-size="pageSize"
          :item-count="urls?.totalCount || 0"
          class="mt-4 justify-end"
        />
      </template>
      <template v-if="canFailures">
        <n-divider>可重试失败链接</n-divider>
        <n-data-table
          :columns="failedColumns"
          :data="failures?.list || []"
          :loading="loadingFailures"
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
  import { computed, h, reactive, ref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useDictStore } from '@/store/modules/dict';
  import {
    List,
    Retry,
    FailedURLs,
    RetryURL,
    URLs,
    Stats,
    type CrawlJob,
    type FrontierRow,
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
  const canURLs = computed(() => hasPermission(['/webSearch/job/urls']));
  const canFailures = computed(() => hasPermission(['/webSearch/job/failed-urls']));
  const canDetail = computed(() => hasPermission(['/webSearch/job/url-detail']));
  const actionRef = ref();
  const siteId = ref<number>();
  const detailId = ref<number>();
  const pageSize = 10;
  const urlPage = ref(1);
  const failurePage = ref(1);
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
    () => (canURLs.value ? { siteId: siteId.value, page: urlPage.value, pageSize } : undefined),
    URLs
  );
  const {
    data: failures,
    loading: loadingFailures,
    reload: loadFailures,
  } = useJobQuery(
    () =>
      canFailures.value ? { siteId: siteId.value, page: failurePage.value, pageSize } : undefined,
    FailedURLs
  );
  const statsColumns = [
    { title: '站点 ID', key: 'siteId' },
    { title: '待处理', key: 'pending' },
    { title: '抓取中', key: 'leased' },
    { title: '抓取完成', key: 'done' },
    { title: '等待重试', key: 'retry' },
    { title: '已排除或终止', key: 'excluded' },
    { title: '其中可重试失败', key: 'failed' },
  ];
  const columns = [
    { title: '任务 ID', key: 'id', width: 90 },
    { title: '站点 ID', key: 'siteId', width: 100 },
    {
      title: '任务状态',
      key: 'status',
      width: 180,
      render: (row: CrawlJob) => dict.getLabel('WebSearchJobStatus', row.status) || row.status,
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
  const urlColumns = [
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
    urlActions(false),
  ];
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
  }
  function applyFilter(values: { siteId?: number }) {
    siteId.value = values.siteId || undefined;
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
