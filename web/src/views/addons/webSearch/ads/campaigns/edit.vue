<template>
  <n-modal
    v-model:show="visible"
    preset="card"
    :title="
      readonly ? '计划详情' : form.id ? `编辑计划 #${form.id} · v${form.version}` : '新建推广计划'
    "
    style="width: min(800px, 96vw)"
    :mask-closable="false"
    :closable="!saving"
    :close-on-esc="!saving"
  >
    <n-form
      :disabled="readonly || saving"
      style="max-height: 68vh; overflow-y: auto; padding-right: 10px"
    >
      <n-space
        ><n-form-item label="广告主 ID" required
          ><n-input-number v-model:value="form.advertiserId" :min="1" :precision="0" /></n-form-item
        ><n-form-item label="广告位" required
          ><n-select v-model:value="form.slot" :options="slots" style="width: 180px" /></n-form-item
        ><n-form-item label="计划优先级"
          ><n-input-number v-model:value="form.priority" :precision="0" :min="0" /></n-form-item
      ></n-space>
      <n-form-item label="标题" required
        ><n-input v-model:value="form.title" maxlength="120" show-count
      /></n-form-item>
      <n-form-item label="描述"
        ><n-input
          type="textarea"
          v-model:value="form.description"
          maxlength="300"
          :rows="2"
          show-count
      /></n-form-item>
      <n-form-item label="HTTPS 落地页（与广告主主机一致）" required
        ><n-input v-model:value="form.url" maxlength="2048" placeholder="https://www.example.com/"
      /></n-form-item>
      <n-form-item label="图标"
        ><AssetInput v-model:value="form.iconPath" :readonly="readonly || saving"
      /></n-form-item>
      <n-form-item label="右栏图片" v-if="form.slot === 'side'"
        ><AssetInput v-model:value="form.imagePath" :readonly="readonly || saving"
      /></n-form-item>
      <n-form-item label="投放时间（本地时间，包含开始、不含结束）" required
        ><n-date-picker v-model:value="range" type="datetimerange" clearable style="width: 100%"
      /></n-form-item>
      <n-divider title-placement="left">关键词与匹配规则</n-divider
      ><n-p>按顺序填写词条、匹配方式与优先级。勾选否定将排除命中的查询，至少保留一个正向词。</n-p>
      <KeyFields v-for="(_, i) in form.keywords" :key="i" v-model="form.keywords[i]"
        ><n-button v-if="!readonly" @click="form.keywords.splice(i, 1)">移除</n-button></KeyFields
      >
      <n-button v-if="!readonly" @click="form.keywords.push(newWord())">添加关键词</n-button>
      <n-alert v-if="!readonly" class="mt-3" type="warning"
        >保存后需重新送审，审核通过后手动启用。</n-alert
      ></n-form
    >
    <template #footer
      ><n-space justify="end"
        ><n-button :disabled="saving" @click="visible = false">关闭</n-button
        ><n-button v-if="!readonly" type="primary" :loading="saving" @click="save"
          >保存草稿</n-button
        ></n-space
      ></template
    >
  </n-modal>
</template>
<script setup lang="ts">
  import { ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { useRoute } from 'vue-router';
  import { Edit, View } from '@/api/addons/webSearch/ads/campaigns';
  import type { Campaign, CampaignKeyword } from '@/api/addons/webSearch/ads/types';
  import { can, adImageSource, options } from '../model';
  import AssetInput from '../AssetInput.vue';
  import KeyFields from '../KeyFields.vue';
  const emit = defineEmits(['saved']);
  const route = useRoute(),
    message = useMessage(),
    slots = options('slot');
  const newWord = (): CampaignKeyword => ({
    text: '',
    mode: 'exact',
    negative: false,
    priority: 0,
  });
  function initial(): Parameters<typeof Edit>[0] {
    return {
      id: 0,
      advertiserId: Number(route.query.advertiserId) || 0,
      version: 0,
      slot: 'top',
      url: '',
      iconPath: '',
      imagePath: '',
      title: '',
      description: '',
      priority: 0,
      startAt: '',
      endAt: '',
      keywords: [newWord()],
    };
  }
  const form = ref(initial()),
    range = ref<[number, number] | null>(null),
    readonly = ref(false),
    visible = ref(false),
    saving = ref(false);
  let serial = 0;
  async function open(r?: Campaign, view = false) {
    if (!can(view ? 'campaigns/view' : 'campaigns/edit') || saving.value) return;
    const current = ++serial;
    const value = initial();
    if (r) {
      const src = can('campaigns/view') ? await View(r.id) : r;
      if (current !== serial) return;
      if (!view && !can('campaigns/view') && !Array.isArray(src.keywords))
        return message.warning('编辑完整计划需要查看详情权限');
      for (const key of Object.keys(value)) if (src[key] != null) value[key] = src[key];
      value.keywords = (src.keywords ?? []).map((k) => ({ ...k }));
    }
    form.value = value;
    const start = Date.parse(value.startAt),
      end = Date.parse(value.endAt);
    range.value = Number.isFinite(start) && Number.isFinite(end) ? [start, end] : null;
    readonly.value = view;
    visible.value = true;
  }
  async function save() {
    if (!can('campaigns/edit') || saving.value || readonly.value) return;
    const f = form.value;
    const dates = range.value;
    if (!f.advertiserId || !f.title.trim() || f.priority == null)
      return message.warning('请完整填写广告主、标题和优先级');
    try {
      const url = new URL(f.url);
      if (url.protocol !== 'https:' || url.username || url.password) throw new Error();
    } catch {
      return message.warning('请填写有效的 HTTPS 落地页');
    }
    if (!dates || dates[0] >= dates[1]) return message.warning('结束时间必须晚于开始时间');
    if ([f.iconPath, f.imagePath].some((p) => p && !adImageSource(p)))
      return message.error('素材地址无效');
    if (
      !f.keywords.some((k) => !k.negative) ||
      f.keywords.some((k) => !k.text.trim() || k.priority == null)
    )
      return message.warning('请填写完整关键词，至少需要一个正向词');
    saving.value = true;
    try {
      await Edit({
        ...f,
        title: f.title.trim(),
        url: f.url.trim(),
        imagePath: f.slot === 'side' ? f.imagePath : '',
        startAt: new Date(dates[0]).toISOString(),
        endAt: new Date(dates[1]).toISOString(),
        keywords: f.keywords.map((k) => ({ ...k, text: k.text.trim() })),
      });
      message.success('推广草稿已保存');
      visible.value = false;
      emit('saved');
    } finally {
      saving.value = false;
    }
  }
  defineExpose({ open });
</script>
