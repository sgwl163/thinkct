<template>
  <n-drawer :show="!!id" width="min(920px, 100vw)" placement="right" @update:show="close">
    <n-drawer-content title="URL 详情" closable>
      <n-spin :show="loading && !record">
        <n-alert v-if="error" type="error" class="mb-4">
          {{ error }}
          <n-button size="small" @click="reload">重试</n-button>
        </n-alert>
        <n-space v-if="record" vertical size="large" class="detail">
          <n-descriptions :title="`选中的抓取记录 #${record.id}`" bordered :column="2" size="small">
            <n-descriptions-item label="请求 URL" :span="2">{{ record.url }}</n-descriptions-item>
            <n-descriptions-item label="站点">
              #{{ record.siteId }} {{ record.siteName || '站点已删除或不存在' }}
              {{ dict.getLabel('sys_normal_disable', record.siteStatus) }}
            </n-descriptions-item>
            <n-descriptions-item label="任务">
              #{{ record.jobId }} · {{ jobStatus(record) }}
            </n-descriptions-item>
            <n-descriptions-item label="抓取状态">{{ crawlStatus(record) }}</n-descriptions-item>
            <n-descriptions-item label="深度 / 尝试次数">
              {{ record.depth === -1 ? '单条重试' : record.depth }} / {{ record.attempts }}
            </n-descriptions-item>
            <n-descriptions-item label="入队时间">{{
              record.createdAt || '—'
            }}</n-descriptions-item>
            <n-descriptions-item label="记录更新时间">{{
              record.updatedAt || '—'
            }}</n-descriptions-item>
            <n-descriptions-item label="最近错误或排除原因" :span="2">
              {{ record.lastError || '—' }}
            </n-descriptions-item>
          </n-descriptions>

          <n-divider>当前索引文档</n-divider>
          <n-alert type="info" :show-icon="false">
            仅匹配同站点、同请求 URL
            的当前有效索引。文档可能由其他任务写入，不能作为所选记录的正文快照。
          </n-alert>
          <template v-if="doc">
            <n-descriptions :column="2" bordered size="small">
              <n-descriptions-item label="标题" :span="2">{{
                doc.title || '—'
              }}</n-descriptions-item>
              <n-descriptions-item label="文档 URL" :span="2">{{ doc.url }}</n-descriptions-item>
              <n-descriptions-item label="文档 ID">{{ doc.id }}</n-descriptions-item>
              <n-descriptions-item label="语言">{{ doc.language || '—' }}</n-descriptions-item>
              <n-descriptions-item label="发布时间">{{
                doc.publishedAt || '—'
              }}</n-descriptions-item>
              <n-descriptions-item label="抓取时间">{{ doc.fetchedAt || '—' }}</n-descriptions-item>
              <n-descriptions-item label="摘要" :span="2">{{
                doc.snippet || '—'
              }}</n-descriptions-item>
              <n-descriptions-item label="图片 URL（仅文本）" :span="2">
                {{ doc.imageUrl || '—' }}
              </n-descriptions-item>
            </n-descriptions>
            <n-collapse>
              <n-collapse-item title="提取正文（纯文本）" name="content">
                <div class="content">{{ doc.content || '暂无正文' }}</div>
              </n-collapse-item>
            </n-collapse>
          </template>
          <n-empty v-else description="未匹配到当前有效索引">
            <template #extra>
              可能尚未索引、站点停用、页面声明 noindex、索引已清理，或重定向及 canonical
              使文档存于其他地址。
            </template>
          </n-empty>

          <n-divider>其他任务中的抓取记录</n-divider>
          <n-text depth="3">同站点、同请求 URL，每个任务一条记录，不包含每次重试的明细。</n-text>
          <n-data-table
            :columns="historyColumns"
            :data="history?.page === page ? history.list : []"
            :loading="loading"
            :row-key="(row) => row.id"
            :scroll-x="840"
            size="small"
          />
          <n-pagination
            v-if="history && history.totalCount > history.pageSize"
            v-model:page="page"
            :page-size="history.pageSize"
            :item-count="history.totalCount"
            class="justify-end"
          />
        </n-space>
      </n-spin>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { useDictStore } from '@/store/modules/dict';
  import { URLDetail, type CrawlRecord } from '@/api/addons/webSearch/job';
  import { useJobQuery } from './useJobQuery';

  const dict = useDictStore();
  const id = defineModel<number>('id');
  const page = ref(1);
  watch(id, () => (page.value = 1));
  const { data, loading, error, reload } = useJobQuery(
    () => (id.value ? { id: id.value, page: page.value, pageSize: 10 } : undefined),
    URLDetail,
    true
  );
  const detail = computed(() => (data.value?.record.id === id.value ? data.value : undefined));
  const record = computed(() => detail.value?.record);
  const doc = computed(() => detail.value?.document);
  const history = computed(() => detail.value?.history);

  function close(show: boolean) {
    if (!show) id.value = undefined;
  }
  function jobStatus(row: CrawlRecord) {
    return dict.getLabel('WebSearchJobStatus', row.jobStatus) || row.jobStatus || '—';
  }
  function crawlStatus(row: CrawlRecord) {
    return dict.getLabel('WebSearchFrontierStatus', row.status) || `状态 ${row.status}`;
  }
  const historyColumns = [
    { title: '任务 ID', key: 'jobId', width: 85 },
    { title: '任务状态', key: 'jobStatus', width: 145, render: jobStatus },
    { title: '抓取状态', key: 'status', width: 120, render: crawlStatus },
    { title: '尝试次数', key: 'attempts', width: 85 },
    {
      title: '记录更新时间',
      key: 'updatedAt',
      width: 170,
      render: (row: CrawlRecord) => row.updatedAt || '—',
    },
    {
      title: '最近错误或排除原因',
      key: 'lastError',
      render: (row: CrawlRecord) => row.lastError || '—',
    },
  ];
</script>

<style scoped>
  .detail {
    overflow-wrap: anywhere;
  }
  .content {
    max-height: 40vh;
    overflow: auto;
    white-space: pre-wrap;
  }
</style>
