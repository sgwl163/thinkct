<template>
  <div class="addon-home">
    <n-card :title="info?.displayTitle || '插件首页'" :loading="loading">
      <n-alert v-if="error" type="error" title="加载失败" class="mb-4">
        {{ error }}
      </n-alert>
      <n-space vertical size="large">
        <n-alert v-if="info?.showWelcome" :type="info?.welcomeType || 'info'" :title="info?.welcomeMessage" />
        <n-descriptions v-if="info?.showPluginInfo" bordered :column="1">
          <n-descriptions-item label="插件名称">{{ info?.name || '—' }}</n-descriptions-item>
          <n-descriptions-item label="插件标题">{{ info?.label || '—' }}</n-descriptions-item>
          <n-descriptions-item label="版本">{{ info?.version || '—' }}</n-descriptions-item>
          <n-descriptions-item label="作者">{{ info?.author || '—' }}</n-descriptions-item>
          <n-descriptions-item label="简介">{{ info?.brief || '—' }}</n-descriptions-item>
        </n-descriptions>
        <n-button v-if="info?.showRefreshButton" type="primary" :loading="loading" @click="loadInfo">
          {{ info?.refreshButtonText || '刷新信息' }}
        </n-button>
        <n-text v-if="info?.footerText">{{ info.footerText }}</n-text>
      </n-space>
    </n-card>
  </div>
</template>

<script lang="ts" setup>
  import { onMounted, ref } from 'vue';
  import { getHomeInfo, type HomeInfo } from '@/api/addons/webSearch/home';

  const info = ref<HomeInfo>();
  const loading = ref(false);
  const error = ref('');

  async function loadInfo() {
    loading.value = true;
    error.value = '';
    try {
      info.value = await getHomeInfo();
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : '请求插件信息失败';
    } finally {
      loading.value = false;
    }
  }

  onMounted(loadInfo);
</script>
