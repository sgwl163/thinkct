<template>
  <n-modal
    v-model:show="visible"
    preset="card"
    class="document-editor"
    :mask-closable="false"
    :closable="!saving"
    :close-on-esc="!saving"
    :title="title"
  >
    <n-spin v-if="loading" description="正在加载文档…" class="document-loading" />
    <n-empty v-else-if="loadFailed" description="无法加载文档详情">
      <template #extra>
        <n-button @click="openModal(documentId)">重试</n-button>
      </template>
    </n-empty>
    <n-scrollbar v-else class="document-fields">
      <BasicForm
        :key="requestId"
        ref="formRef"
        :schemas="schemas"
        layout="vertical"
        label-placement="top"
        :show-action-button-group="false"
        :disabled="!canEdit || saving"
        @register="registerForm"
        @submit.prevent
      >
        <template #publishedAt="{ model }">
          <n-date-picker
            v-model:formatted-value="model.publishedAt"
            type="datetime"
            value-format="yyyy-MM-dd HH:mm:ss"
            class="w-full"
            clearable
          />
        </template>
        <template #status="{ value }">
          {{ statusLabel(value) }}
        </template>
      </BasicForm>
    </n-scrollbar>
    <template #footer>
      <n-space justify="end">
        <n-button :disabled="saving" @click="visible = false">关闭</n-button>
        <n-button v-if="canEdit" type="primary" :loading="saving" @click="submit">保存</n-button>
      </n-space>
    </template>
  </n-modal>
</template>

<script lang="ts" setup>
  import { computed, ref, shallowRef } from 'vue';
  import { useMessage } from 'naive-ui';
  import { BasicForm, type FormActionType } from '@/components/Form';
  import { usePermission } from '@/hooks/web/usePermission';
  import { Edit, View, type DocumentDetail } from '@/api/addons/webSearch/document';
  import { canChangeStatus, editorSchemas, newState, statusLabel, type State } from './model';

  const emit = defineEmits<{ saved: [] }>();
  const { hasPermission } = usePermission();
  const message = useMessage();
  const visible = ref(false);
  const loading = ref(false);
  const loadFailed = ref(false);
  const saving = ref(false);
  const requestId = ref(0);
  const documentId = ref<number>();
  const detail = shallowRef<DocumentDetail>();
  const formRef = ref<{ formModel: State }>();
  const formActions = shallowRef<FormActionType>();
  const schemas = computed(() => editorSchemas(documentId.value === undefined));
  const canEdit = computed(
    () =>
      !loading.value &&
      !loadFailed.value &&
      hasPermission(['/webSearch/document/edit']) &&
      (documentId.value === undefined || (detail.value && canChangeStatus(detail.value.status)))
  );
  const title = computed(() => {
    if (documentId.value === undefined) return '新增已收录内容';
    return canEdit.value ? '编辑已收录内容' : '查看已收录内容';
  });

  function registerForm(actions: FormActionType) {
    formActions.value = actions;
    void actions.setFieldsValue(newState(detail.value));
  }

  async function openModal(id?: number) {
    if (saving.value) return;
    if (!hasPermission([id === undefined ? '/webSearch/document/edit' : '/webSearch/document/view'])) {
      return;
    }
    const current = ++requestId.value;
    documentId.value = id;
    detail.value = undefined;
    formActions.value = undefined;
    loadFailed.value = false;
    loading.value = id !== undefined;
    visible.value = true;
    if (id === undefined) return;

    try {
      const result = await View({ id });
      if (current === requestId.value && visible.value) detail.value = result;
    } catch {
      if (current === requestId.value) loadFailed.value = true;
    } finally {
      if (current === requestId.value) loading.value = false;
    }
  }

  async function submit() {
    if (!canEdit.value || saving.value || !formRef.value || !formActions.value) return;
    const form = formRef.value.formModel;
    const id = documentId.value;
    saving.value = true;
    try {
      await formActions.value.validate();
      if (form.siteId === null) return;
      const { siteId, url, title, snippet, language, publishedAt, content } = form;
      const fields = { siteId, url, title, snippet, language, publishedAt, content };
      // Read the raw model so body whitespace and an explicitly cleared date are retained.
      await Edit(id === undefined ? { ...fields, status: form.status } : { ...fields, id });
      visible.value = false;
      message.success('已收录内容已保存');
      emit('saved');
    } catch {
      // Form validation and the HTTP client display their own errors.
    } finally {
      saving.value = false;
    }
  }

  defineExpose({ openModal });
</script>

<style scoped>
  .document-editor {
    width: min(900px, 96vw);
  }

  .document-fields {
    max-height: 68vh;
    padding-right: 16px;
  }

  .document-loading {
    display: flex;
    min-height: 120px;
    align-items: center;
    justify-content: center;
  }
</style>
