<template>
  <AdTable
    title="推广报表"
    page="reports"
    :request="report"
    :columns="daily ? summary : columns"
    :width="daily ? 1080 : 2180"
    ref="table"
    ><template #intro
      ><n-radio-group
        :value="daily ? 'daily' : 'detail'"
        @update:value="switchView"
        aria-label="报表视图"
      >
        <n-radio-button value="detail">关键词明细</n-radio-button>
        <n-radio-button value="daily">每日汇总</n-radio-button></n-radio-group
      >
      <n-p v-if="daily"
        >按 UTC 日期汇总所有符合筛选条件的记录，仅显示有记录的日期。点击归属首次有效曝光日期。</n-p
      >
      <n-p v-else class="mb-4"
        >按 UTC
        日期、计划版本及关键词查看排名变化。候选均位越小越靠前，首位率按命中次数计算。自然首页均位仅统计官网实际出现的位置。点击归属首次有效曝光日期，无曝光时点击率显示为「—」。</n-p
      ></template
    ></AdTable
  >
</template>
<script setup lang="ts">
  import AdTable from '../AdTable.vue';
  import { ref, nextTick } from 'vue';
  import type { PageParams } from '@/api/addons/webSearch/ads/types';
  import { col, metrics, dailyMetrics } from '../model';
  import { List } from '@/api/addons/webSearch/ads/reports';
  const columns = [
    { ...col('日期（UTC）', 'date', 142), fixed: 'left' },
    col('关键词', 'text', 150),
    ...metrics,
  ];
  const summary = [columns[0], ...dailyMetrics];
  const daily = ref(false),
    table = ref();
  function report(params: PageParams) {
    return List({ ...params, daily: daily.value });
  }
  async function switchView(view: string) {
    daily.value = view === 'daily';
    await nextTick();
    table.value?.firstPage();
  }
</script>
