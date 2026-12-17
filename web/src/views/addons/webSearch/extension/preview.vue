<template>
  <n-modal
    v-model:show="visible"
    preset="card"
    class="extension-preview"
    style="width: min(680px, 96vw)"
    title="匹配预览"
    :mask-closable="false"
  >
    <n-scrollbar class="preview-body">
      <n-alert type="info" :show-icon="false" class="mb-4">
        {{
          draft
            ? `只测试当前规则“${draft.name}”，按启用状态预览，不保存修改。`
            : '测试所有已启用的规则。'
        }}
        预览仅检验第一页的规则匹配，不查询索引或记录点击。第 2 到 10
        位需要有对应的自然结果才会展示。
      </n-alert>
      <n-form label-placement="top" :disabled="loading" @submit.prevent="runPreview">
        <n-grid cols="1 m:3" responsive="screen" :x-gap="14">
          <n-gi span="1 m:2"
            ><n-form-item label="搜索词"
              ><n-input
                v-model:value="query"
                :maxlength="200"
                placeholder="请输入测试搜索词"
                @keyup.enter.prevent="runPreview" /></n-form-item
          ></n-gi>
          <n-gi
            ><n-form-item label="访客设备"
              ><n-select v-model:value="device" :options="devices" /></n-form-item
          ></n-gi>
        </n-grid>
      </n-form>
      <n-empty v-if="result && !result.matchedCount" description="没有匹配的规则" />
      <template v-else-if="result">
        <n-text>共命中 {{ result.matchedCount }} 条规则，第三方小工具在管理端仅显示代码。</n-text>
        <n-card
          v-for="item in result.extensions"
          :key="item.id"
          size="small"
          class="mt-3"
          :title="item.name"
        >
          <template #header-extra
            ><n-tag size="small">{{
              dict.getLabel('WebSearchExtensionAudience', item.audience)
            }}</n-tag></template
          >
          <template v-for="field in fields" :key="field">
            <div v-if="item[field]" class="mb-2">
              <n-text depth="3">{{
                field === 'content' ? `第 ${item.position} 条自然结果前` : '右栏'
              }}</n-text>
              <iframe
                v-if="!item[field].includes('<iframe')"
                sandbox=""
                referrerpolicy="no-referrer"
                :title="item.name"
                :srcdoc="item[field]"
                class="preview-frame"
              ></iframe>
              <n-code v-else :code="item[field]" word-wrap />
            </div>
          </template>
        </n-card>
      </template>
    </n-scrollbar>
    <template #footer>
      <n-space justify="end">
        <n-button @click="visible = false">关闭</n-button>
        <n-button type="primary" :loading="loading" :disabled="!query.trim()" @click="runPreview"
          >测试匹配</n-button
        >
      </n-space>
    </template>
  </n-modal>
</template>

<script lang="ts" setup>
  import { ref, watch } from 'vue';
  import { useDictStore } from '@/store/modules/dict';
  import {
    Preview,
    type ExtensionRule,
    type PreviewResult,
  } from '@/api/addons/webSearch/extension';
  import { devices } from './model';

  const dict = useDictStore();
  const visible = ref(false);
  const loading = ref(false);
  const draft = ref<ExtensionRule>();
  const query = ref('');
  const device = ref('desktop');
  const result = ref<PreviewResult>();
  const fields = ['content', 'sidebarContent'] as const;
  let previewVersion = 0;
  watch(
    [visible, query, device],
    () => {
      previewVersion += 1;
      loading.value = false;
      result.value = undefined;
    },
    { flush: 'sync' }
  );

  function openModal(rule?: ExtensionRule) {
    draft.value = rule;
    query.value =
      rule && rule.matchMode !== 'regex' ? rule.keywords.split('|')[0].trim().slice(0, 200) : '';
    device.value = rule?.audience === 'mobile' ? 'mobile' : 'desktop';
    result.value = undefined;
    visible.value = true;
  }
  async function runPreview() {
    if (loading.value || !query.value.trim()) return;
    loading.value = true;
    result.value = undefined;
    const version = ++previewVersion;
    try {
      const data = await Preview({
        query: query.value.trim(),
        device: device.value,
        page: 1,
        pageSize: 10,
        rule: draft.value,
      });
      if (version === previewVersion) result.value = data;
    } finally {
      if (version === previewVersion) loading.value = false;
    }
  }
  defineExpose({ openModal });
</script>

<style scoped>
  .preview-body {
    max-height: 68vh;
  }
  .preview-frame {
    display: block;
    width: 100%;
    height: 140px;
    border: 0;
    background: white;
  }
</style>
