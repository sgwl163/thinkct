<template>
  <n-drawer v-model:show="show" :width="900" placement="right">
    <n-drawer-content title="搜索效果预览" closable>
      <n-space vertical size="large">
        <n-alert type="info" :show-icon="false">
          这里直接调用前台搜索接口，结果排序、中文匹配和图片与前台保持一致。
        </n-alert>
        <n-form inline :model="form" @submit.prevent="search(1)">
          <n-form-item label="关键词" required>
            <n-input
              v-model:value="form.query"
              placeholder="输入中文或中英文关键词"
              clearable
              @keyup.enter="search(1)"
            />
          </n-form-item>
          <n-form-item label="站点">
            <n-select
              v-model:value="form.site"
              :options="siteOptions"
              clearable
              filterable
              placeholder="全部已启用站点"
              style="width: 210px"
            />
          </n-form-item>
          <n-form-item label="时间范围">
            <n-select v-model:value="form.period" :options="periodOptions" style="width: 130px" />
          </n-form-item>
          <n-form-item>
            <n-button type="primary" :loading="loading" @click="search(1)">搜索</n-button>
          </n-form-item>
        </n-form>

        <n-alert v-if="error" type="error" :show-icon="false">{{ error }}</n-alert>
        <n-space v-if="response" align="center">
          <n-text>共 {{ response.total }} 条结果</n-text>
          <n-text depth="3">耗时 {{ response.responseTime }} ms</n-text>
          <n-text depth="3">按相关性排序</n-text>
        </n-space>
        <n-space v-if="response?.relatedSearches?.length" align="center">
          <n-text depth="3">相关搜索</n-text>
          <n-button
            v-for="term in response.relatedSearches"
            :key="term"
            size="small"
            round
            :disabled="loading"
            @click="
              form.query = term;
              search(1);
            "
            >{{ term }}</n-button
          >
        </n-space>
        <n-space v-if="response?.recommendations?.length" vertical>
          <n-text depth="3">相关推荐</n-text>
          <template v-for="item in response.recommendations" :key="item.id">
            <a
              v-if="/^https?:\/\//i.test(item.url)"
              :href="item.url"
              target="_blank"
              rel="noopener noreferrer"
              >{{ item.title }} · {{ item.siteName }}</a
            >
          </template>
        </n-space>
        <n-empty v-if="response && response.results.length === 0" description="没有找到匹配结果" />
        <n-spin :show="loading">
          <n-space vertical size="large">
            <article
              v-for="(item, index) in response?.results || []"
              :key="item.id"
              class="result-card"
            >
              <div class="result-copy">
                <n-text depth="3" class="result-meta"
                  >{{ index + 1 + (response!.page - 1) * response!.pageSize }}.
                  {{ item.siteName }}</n-text
                >
                <a :href="item.url" target="_blank" rel="noopener noreferrer" class="result-title">
                  <template
                    v-for="(part, partIndex) in splitHighlightedText(
                      item.title,
                      response?.highlightTerms || [response?.query || '']
                    )"
                    :key="partIndex"
                  >
                    <mark v-if="part.highlighted">{{ part.text }}</mark
                    ><template v-else>{{ part.text }}</template>
                  </template>
                </a>
                <p class="result-snippet">
                  <template
                    v-for="(part, partIndex) in splitHighlightedText(
                      item.snippet,
                      response?.highlightTerms || [response?.query || '']
                    )"
                    :key="partIndex"
                  >
                    <mark v-if="part.highlighted">{{ part.text }}</mark
                    ><template v-else>{{ part.text }}</template>
                  </template>
                </p>
                <n-text depth="3" class="result-url">{{ item.url }}</n-text>
              </div>
              <img
                v-if="item.imageUrl"
                :src="item.imageUrl"
                class="result-image"
                alt=""
                @error="hideImage"
              />
            </article>
          </n-space>
        </n-spin>
        <div v-if="response && response.total > response.pageSize" class="pagination">
          <n-pagination
            :page="response.page"
            :page-size="response.pageSize"
            :item-count="response.total"
            :page-sizes="[10, 20]"
            show-size-picker
            @update:page="search"
            @update:page-size="changePageSize"
          />
        </div>
      </n-space>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts" setup>
  import { computed, reactive, ref, watch } from 'vue';
  import {
    SearchPreview as requestSearch,
    type SearchPreviewResponse,
  } from '@/api/addons/webSearch/search';
  import type { SearchSite } from '@/api/addons/webSearch/site';

  const props = defineProps<{ sites: SearchSite[] }>();
  const show = defineModel<boolean>('show', { default: false });
  const form = reactive({
    query: '',
    site: undefined as string | undefined,
    period: '' as '' | 'hour' | 'day' | 'week' | 'month' | 'year',
    pageSize: 10,
  });
  const response = ref<SearchPreviewResponse>();
  const loading = ref(false);
  const error = ref('');
  const periodOptions = [
    { label: '不限时间', value: '' },
    { label: '最近一小时', value: 'hour' },
    { label: '最近一天', value: 'day' },
    { label: '最近一周', value: 'week' },
    { label: '最近一月', value: 'month' },
    { label: '最近一年', value: 'year' },
  ];
  const siteOptions = computed(() =>
    props.sites
      .filter((site) => site.status === 1)
      .flatMap((site) => {
        try {
          const hostname = new URL(site.startUrl).hostname;
          return [{ label: `${site.name} (${hostname})`, value: hostname }];
        } catch {
          return [];
        }
      })
  );

  watch(show, (isShown) => {
    if (isShown && form.query.trim()) search(1);
  });

  function open(query = '', site?: SearchSite) {
    form.query = query;
    form.site = undefined;
    if (site) {
      try {
        form.site = new URL(site.startUrl).hostname;
      } catch {
        form.site = undefined;
      }
    }
    form.period = '';
    form.pageSize = 10;
    response.value = undefined;
    error.value = '';
    show.value = true;
  }

  async function search(page = 1) {
    const query = form.query.trim();
    if (!query) {
      error.value = '请输入搜索关键词';
      response.value = undefined;
      return;
    }
    loading.value = true;
    error.value = '';
    try {
      response.value = await requestSearch({
        query,
        page,
        pageSize: form.pageSize,
        site: form.site,
        period: form.period,
      });
    } catch (cause) {
      response.value = undefined;
      error.value = cause instanceof Error ? cause.message : '搜索请求失败';
    } finally {
      loading.value = false;
    }
  }

  function changePageSize(pageSize: number) {
    form.pageSize = pageSize;
    search(1);
  }

  function splitHighlightedText(text: string, terms: string[]) {
    const validTerms = [...new Set(terms.filter(Boolean))].sort((a, b) => b.length - a.length);
    if (!text || validTerms.length === 0) return [{ text, highlighted: false }];
    const expression = new RegExp(validTerms.map(escapeRegExp).join('|'), 'giu');
    const parts: { text: string; highlighted: boolean }[] = [];
    let cursor = 0;
    for (const match of text.matchAll(expression)) {
      const start = match.index ?? 0;
      if (start > cursor) parts.push({ text: text.slice(cursor, start), highlighted: false });
      parts.push({ text: match[0], highlighted: true });
      cursor = start + match[0].length;
    }
    if (cursor < text.length) parts.push({ text: text.slice(cursor), highlighted: false });
    return parts.length ? parts : [{ text, highlighted: false }];
  }

  function escapeRegExp(value: string) {
    return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  function hideImage(event: Event) {
    (event.target as HTMLImageElement).hidden = true;
  }

  defineExpose({ open });
</script>

<style scoped>
  .result-card {
    display: flex;
    gap: 20px;
    justify-content: space-between;
    border-bottom: 1px solid var(--border-color, #eee);
    padding-bottom: 20px;
  }
  .result-copy {
    min-width: 0;
  }
  .result-meta,
  .result-url {
    display: block;
    font-size: 12px;
  }
  .result-title {
    display: block;
    margin: 6px 0;
    color: #2080f0;
    font-size: 18px;
    text-decoration: none;
  }
  .result-title:hover {
    text-decoration: underline;
  }
  .result-snippet {
    margin: 0 0 8px;
    line-height: 1.7;
    white-space: pre-wrap;
  }
  mark {
    background: #fff0a6;
    color: inherit;
  }
  .result-image {
    width: 140px;
    height: 100px;
    object-fit: cover;
    border-radius: 6px;
    flex-shrink: 0;
  }
  .pagination {
    display: flex;
    justify-content: center;
    margin-top: 20px;
  }
  @media (max-width: 640px) {
    .result-card {
      gap: 10px;
    }
    .result-image {
      width: 80px;
      height: 70px;
    }
  }
</style>
