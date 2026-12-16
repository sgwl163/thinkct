<template>
  <div class="fields"
    ><n-input
      v-if="!batch"
      v-model:value="keyword.text"
      maxlength="100"
      placeholder="输入关键词"
      aria-label="关键词" /><n-select
      v-model:value="keyword.mode"
      :options="modes"
      aria-label="匹配方式" /><n-input-number
      v-model:value="keyword.priority"
      :precision="0"
      :min="0"
      placeholder="优先级"
      aria-label="关键词优先级" /><n-checkbox v-model:checked="keyword.negative">否定</n-checkbox
    ><slot></slot
  ></div>
</template>
<script lang="ts" setup>
  import { computed } from 'vue';
  import type { CampaignKeyword } from '@/api/addons/webSearch/ads/types';
  import { options } from './model';
  defineProps<{ batch?: boolean }>();
  const keyword = defineModel<CampaignKeyword>({ required: true });
  const all = options('mode');
  const modes = computed(() =>
    all.value.filter((o) => o.value === 'exact' || o.value === 'phrase')
  );
</script>
<style scoped>
  .fields {
    display: grid;
    grid-template-columns: minmax(110px, 1fr) 118px 118px auto auto;
    gap: 8px;
    align-items: center;
    margin-bottom: 10px;
  }
  @media (max-width: 680px) {
    .fields {
      grid-template-columns: 1fr 1fr;
    }
  }
</style>
