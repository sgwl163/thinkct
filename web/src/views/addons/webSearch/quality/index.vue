<template>
  <div>
    <div class="n-layout-page-header">
      <n-card title="搜索质量" :bordered="false">
        统计公开搜索的首页请求，翻页与后台测试不计入。一次搜索点击多个自然结果，点击率只计算一次。
      </n-card>
    </div>
    <n-card class="proCard" :bordered="false">
      <n-space align="center" class="mb-4">
        <n-radio-group v-model:value="days" aria-label="统计时段" @update:value="load">
          <n-radio-button v-for="n in [1, 7, 30]" :key="n" :value="n">近 {{ n }} 天</n-radio-button>
        </n-radio-group>
        <n-button :loading="loading" @click="load(days)">刷新</n-button>
      </n-space>
      <n-spin :show="loading">
        <n-alert v-if="failed" type="error">读取统计失败，请刷新重试。</n-alert>
        <template v-if="data">
          <n-alert v-if="!data.enabled" type="warning" class="mb-4">
            当前未启用统计采集。请检查 HotGo 服务端统计密钥，已有记录仍可查看。
          </n-alert>
          <n-empty v-if="!data.searches" description="此时段还没有搜索记录" />
          <template v-else>
            <n-descriptions bordered :column="1" label-placement="left">
              <n-descriptions-item label="搜索次数">{{ data.searches }}</n-descriptions-item>
              <n-descriptions-item label="无结果率"
                >{{ rate(data.empty, data.searches) }}（{{ data.empty }} 次）</n-descriptions-item
              >
              <n-descriptions-item label="自然结果点击率"
                >{{ rate(data.clicked, data.eligible) }}（{{ data.clicked }} /
                {{ data.eligible }} 次有结果的搜索）</n-descriptions-item
              >
              <n-descriptions-item label="自然结果点击"
                >{{ data.organicClicks }} 次</n-descriptions-item
              >
              <n-descriptions-item label="相关推荐点击"
                >{{ data.recommendationClicks }} 次</n-descriptions-item
              >
              <n-descriptions-item label="平均搜索耗时"
                >{{ data.averageMs }} 毫秒</n-descriptions-item
              >
            </n-descriptions>
            <p class="my-4"
              >各榜单最多显示 20 个词，仅列出在对应榜单中出现至少 3 次的词。疑似敏感词不展示。</p
            >
            <n-grid cols="1 m:2" responsive="screen" :x-gap="16" :y-gap="16">
              <n-grid-item v-for="group in groups" :key="group.key">
                <n-card :title="group.title" size="small">
                  <n-data-table :columns="columns" :data="data[group.key] || []" :bordered="false">
                    <template #empty>暂无达到显示门槛的搜索词</template>
                  </n-data-table>
                </n-card>
              </n-grid-item>
            </n-grid>
          </template>
        </template>
      </n-spin>
    </n-card>
  </div>
</template>

<script setup lang="ts">
  import { onMounted, ref } from 'vue';
  import { getQuality, type SearchQuality } from '@/api/addons/webSearch/quality';

  const days = ref(7);
  const data = ref<SearchQuality>();
  const loading = ref(false);
  const failed = ref(false);
  const groups = [
    { key: 'hot', title: '热门搜索词' },
    { key: 'noResults', title: '无结果搜索词' },
  ] as const;
  const columns = [
    { title: '搜索词', key: 'keyword', ellipsis: { tooltip: true } },
    { title: '次数', key: 'count', width: 100 },
  ];
  const rate = (n: number, total: number) => (total ? `${((100 * n) / total).toFixed(1)}%` : '—');
  let version = 0;
  async function load(range: number) {
    const current = ++version;
    data.value = undefined;
    loading.value = true;
    failed.value = false;
    try {
      const value = await getQuality(range);
      if (current === version) data.value = value;
    } catch {
      if (current === version) failed.value = true;
    } finally {
      if (current === version) loading.value = false;
    }
  }
  onMounted(() => load(days.value));
</script>
