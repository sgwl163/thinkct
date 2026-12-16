<template>
  <n-card class="proCard" title="广告推广概览" :bordered="false">
    <template #header-extra
      ><n-button v-if="can('overview/list')" :loading="busy" @click="load">刷新</n-button></template
    >
    <n-empty v-if="!can('overview/list')" description="无查看权限" />
    <n-spin v-else :show="busy"
      ><n-alert v-if="failed" type="error">暂时无法获取概览，请重新刷新。</n-alert>
      <template v-else-if="data"
        ><n-space vertical size="large">
          <n-alert :type="data.collecting ? 'info' : 'warning'"
            >{{
              data.collecting ? '正在采集推广事件' : '当前未采集推广事件，已记录的历史数据仍可查看'
            }}。今日数据按 UTC 日期统计。</n-alert
          >
          <n-alert v-if="data.expiring > 0" type="warning">
            未来 7 天有 {{ data.expiring }} 个已审核计划到期（含暂停中的计划）。
            <n-button
              v-if="can('campaigns/list')"
              text
              type="primary"
              @click="go('campaigns', { expiring: 1 })"
              >按到期时间查看</n-button
            >
          </n-alert>
          <div class="metrics"
            ><n-card v-for="item in items" :key="item.key" size="small">
              <n-statistic :label="item.title" :value="data[item.key] ?? '—'" />
              <n-button
                v-if="can(`${item.page}/list`)"
                text
                type="primary"
                @click="go(item.page, item.status ? { status: item.status } : {})"
                >{{ item.link }}</n-button
              >
            </n-card></div
          >
          <n-space
            ><n-button
              v-for="item in links.filter((link) => can(`${link.page}/list`))"
              :key="item.page"
              @click="go(item.page, {})"
              >{{ item.name }}</n-button
            ></n-space
          >
        </n-space></template
      ></n-spin
    ></n-card
  >
</template>
<script lang="ts" setup>
  import { ref, onMounted } from 'vue';
  import { List } from '@/api/addons/webSearch/ads/overview';
  import type { Overview } from '@/api/addons/webSearch/ads/types';
  import { can, useNavigation } from '../model';
  const go = useNavigation();
  const data = ref<Overview>(),
    busy = ref(false),
    failed = ref(false);
  const items = [
    { key: 'pending', title: '待处理申请', page: 'applications', status: 'new', link: '处理申请' },
    {
      key: 'reviewing',
      title: '待审核计划',
      page: 'campaigns',
      status: 'pending',
      link: '进入审核',
    },
    {
      key: 'active',
      title: '当前投放计划',
      page: 'campaigns',
      status: 'approved',
      link: '查看已通过计划',
    },
    {
      key: 'impressions',
      title: '今日有效曝光',
      page: 'reports',
      status: '',
      link: '查看曝光明细',
    },
    { key: 'clicks', title: '今日有效点击', page: 'reports', status: '', link: '查看点击明细' },
  ] as const;
  const links = [
    { page: 'advertisers', name: '广告主管理' },
    { page: 'keywords', name: '关键词排名' },
    { page: 'settings', name: '推广设置' },
  ];
  async function load() {
    if (busy.value || !can('overview/list')) return;
    busy.value = true;
    try {
      data.value = await List();
      failed.value = false;
    } catch {
      failed.value = true;
    } finally {
      busy.value = false;
    }
  }
  onMounted(load);
</script>
<style scoped>
  .metrics {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 175px), 1fr));
    gap: 14px;
    font-variant-numeric: tabular-nums;
  }
  .metrics .n-button {
    margin-top: 14px;
  }
</style>
