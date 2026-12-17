<template>
  <n-modal
    v-model:show="visible"
    preset="card"
    class="extension-editor"
    style="width: min(800px, 96vw)"
    :mask-closable="false"
    :closable="!saving"
    :close-on-esc="!saving"
    :title="!canEdit ? '查看规则' : form.id ? '编辑规则' : '添加规则'"
  >
    <n-scrollbar class="extension-fields">
      <n-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-placement="top"
        :disabled="!canEdit || saving"
        class="pr-4"
      >
        <n-grid cols="1 m:2" responsive="screen" :x-gap="18">
          <n-gi
            ><n-form-item label="规则名称" path="name"
              ><n-input
                v-model:value="form.name"
                :maxlength="100"
                placeholder="例如：产品文档入口（名称会随结果公开）" /></n-form-item
          ></n-gi>
          <n-gi
            ><n-form-item label="状态"
              ><n-select v-model:value="form.status" :options="statuses" /></n-form-item
          ></n-gi>
          <n-gi
            ><n-form-item label="访客类别"
              ><n-select v-model:value="form.audience" :options="audiences" /></n-form-item
          ></n-gi>
          <n-gi
            ><n-form-item label="匹配方式"
              ><n-select v-model:value="form.matchMode" :options="modes" /></n-form-item
          ></n-gi>
        </n-grid>
        <n-form-item label="关键词或正则表达式" path="keywords">
          <n-input
            v-model:value="form.keywords"
            :maxlength="1000"
            show-count
            :placeholder="
              form.matchMode === 'regex'
                ? 'Go RE2 表达式，例如 ^(商品|产品)$，忽略大小写可加 (?i)'
                : '多个词用 | 分隔，任一命中即可，不区分大小写'
            "
          />
        </n-form-item>
        <n-grid cols="1 m:2" responsive="screen" :x-gap="18">
          <n-gi
            ><n-form-item label="插入到第几条自然结果前" path="position"
              ><n-input-number
                v-model:value="form.position"
                :min="1"
                :max="10"
                :precision="0"
                class="w-full" /></n-form-item
          ></n-gi>
          <n-gi
            ><n-form-item label="排序值（小值优先）" path="sort"
              ><n-input-number
                v-model:value="form.sort"
                :min="0"
                :max="2147483647"
                :precision="0"
                class="w-full" /></n-form-item
          ></n-gi>
        </n-grid>
        <n-alert type="info" :show-icon="false" class="mb-3">
          两个区域至少填写一处。支持普通文本、基础 HTML、HTTP/HTTPS iframe 和旧版 object/embed
          模板。脚本、样式和事件属性将被过滤。HTTPS 页面可能拦截 HTTP 小工具，建议使用 HTTPS
          地址；现代浏览器已不支持 Flash 播放。在正文或链接路径、参数中使用 {q} 或 {$q}
          引用搜索词，每个区域最多 16 处。含搜索词的外部小工具会收到访客的搜索词，请仅使用可信来源。
        </n-alert>
        <n-form-item label="结果区内容">
          <n-input
            v-model:value="form.content"
            type="textarea"
            :rows="4"
            :count-graphemes="byteCount"
            :maxlength="20000"
            show-count
            placeholder="例如 <p>查看 <strong>{q}</strong> 的产品文档</p>，限 20000 字节"
          />
        </n-form-item>
        <n-form-item label="右栏内容">
          <n-input
            v-model:value="form.sidebarContent"
            type="textarea"
            :rows="4"
            :count-graphemes="byteCount"
            :maxlength="20000"
            show-count
            placeholder="窄屏时显示在主结果下方，限 20000 字节"
          />
        </n-form-item>
      </n-form>
    </n-scrollbar>
    <template #footer>
      <n-space justify="end">
        <n-button :disabled="saving" @click="visible = false">关闭</n-button>
        <n-button
          v-if="hasPermission(['/webSearch/extension/preview'])"
          :disabled="saving"
          @click="submit(true)"
          >预览此规则</n-button
        >
        <n-button v-if="canEdit" type="primary" :loading="saving" @click="submit(false)"
          >保存</n-button
        >
      </n-space>
    </template>
  </n-modal>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useMessage, type FormInst } from 'naive-ui';
  import { usePermission } from '@/hooks/web/usePermission';
  import { Edit, View, type ExtensionRule } from '@/api/addons/webSearch/extension';
  import { audiences, modes, newState, rules, statuses } from './model';

  const emit = defineEmits<{ saved: []; preview: [rule: ExtensionRule] }>();
  const { hasPermission } = usePermission();
  const canEdit = computed(() => hasPermission(['/webSearch/extension/edit']));
  const message = useMessage();
  const visible = ref(false);
  const saving = ref(false);
  const formRef = ref<FormInst>();
  const form = ref(newState());
  const encoder = new TextEncoder();
  const byteCount = (value: string) => encoder.encode(value).length;

  async function openModal(id?: number) {
    form.value = newState(id ? await View({ id }) : undefined);
    formRef.value?.restoreValidation();
    visible.value = true;
  }
  async function submit(preview: boolean) {
    if (saving.value || !formRef.value) return;
    const valid = await formRef.value.validate().then(
      () => true,
      () => false
    );
    if (!valid) return;
    if (!form.value.content.trim() && !form.value.sidebarContent.trim()) {
      message.warning('请填写结果区内容或右栏内容');
      return;
    }
    if (preview) return emit('preview', { ...form.value });
    saving.value = true;
    try {
      await Edit({ ...form.value });
      visible.value = false;
      message.success('扩展规则已保存');
      emit('saved');
    } finally {
      saving.value = false;
    }
  }
  defineExpose({ openModal });
</script>

<style scoped>
  .extension-fields {
    max-height: 68vh;
  }
</style>
