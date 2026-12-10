<template>
  <div>
    <n-modal
      :show="showModal"
      @update:show="onUpdateShow"
      :mask-closable="false"
      :show-icon="false"
      preset="dialog"
      transform-origin="center"
      :title="formValue.id > 0 ? '编辑栏目 #' + formValue.id : '添加栏目'"
      class="channel-modal"
    >
      <n-scrollbar class="channel-scrollbar pr-5">
        <n-spin :show="loading" description="请稍候...">
          <n-alert v-if="loadError" type="error" class="mb-4">{{ loadError }}</n-alert>
          <n-form
            :disabled="loading || !detailLoaded"
            ref="formRef"
            :model="formValue"
            :rules="rules"
            :label-placement="isNarrowViewport ? 'top' : 'left'"
            :label-width="100"
            class="py-4"
          >
            <n-grid cols="1 640:2" responsive="self" :x-gap="12">
              <n-gi span="1 640:2">
                <n-form-item label="上级频道" path="pid">
                  <n-tree-select
                    :options="treeOption"
                    v-model:value="formValue.pid"
                    key-field="id"
                    label-field="name"
                    clearable
                    filterable
                    default-expand-all
                    show-path
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="频道名称" path="name">
                  <n-input placeholder="请输入频道名称" v-model:value="formValue.name" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="路由别名" path="diyname">
                  <n-input
                    placeholder="如 company-profile"
                    v-model:value="formValue.diyname"
                    :maxlength="64"
                  />
                </n-form-item>
              </n-gi>
              <n-gi :span="needsModel ? '1' : '1 640:2'">
                <n-form-item label="类型" path="type">
                  <n-select
                    v-model:value="formValue.type"
                    :options="channelTypeOptions"
                    placeholder="请选择类型"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1" v-if="needsModel">
                <n-form-item label="模型" path="model" required>
                  <n-select
                    v-model:value="formValue.model"
                    :options="modelOptions"
                    placeholder="请选择模型"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1" v-if="formValue.type !== 'link'">
                <n-form-item label="模板地址" path="template" :required="needsModel">
                  <n-input
                    placeholder="请输入模板名称，单页留空使用 default"
                    v-model:value="formValue.template"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1" v-if="formValue.type === 'link'">
                <n-form-item label="跳转链接" path="url">
                  <n-input
                    placeholder="请输入跳转链接（类型为跳转链接时填写）"
                    v-model:value="formValue.url"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="路由预览">
                  <n-text depth="3">{{
                    routePreview || '填写路由别名后显示（跳转类型使用目标链接）'
                  }}</n-text>
                </n-form-item>
              </n-gi>
              <n-gi span="1 640:2" v-if="formValue.type === 'list'">
                <n-divider title-placement="left">栏目列表设置</n-divider>
                <n-grid cols="1 640:2" responsive="self" :x-gap="12">
                  <n-gi>
                    <n-form-item label="每页显示条数" path="listPageSize">
                      <n-input-number
                        v-model:value="formValue.listPageSize"
                        :min="1"
                        :max="100"
                        :precision="0"
                        placeholder="默认 12 条"
                        class="channel-full-width"
                      />
                    </n-form-item>
                  </n-gi>
                  <n-gi>
                    <n-form-item label="内容默认排序">
                      <n-text>按创建时间倒序</n-text>
                    </n-form-item>
                  </n-gi>
                </n-grid>
              </n-gi>
              <n-gi span="1 640:2" v-if="formValue.type === 'page'">
                <n-alert type="info" class="channel-hint">
                  填写 page 目录下的模板名称（不含 .tsx），例如
                  about、services、contact；每个频道可使用不同模板，留空使用
                  default。模板文件需先在网站项目中添加。正文与频道设置一起保存。
                </n-alert>
              </n-gi>
              <n-gi span="1 640:2" v-if="formValue.type === 'page' && detailLoaded">
                <n-form-item label="正文" path="content">
                  <div class="channel-editor" :inert="formBtnLoading">
                    <Editor :key="editorKey" v-model:value="formValue.content" />
                  </div>
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="跳转方式" path="target">
                  <n-select
                    v-model:value="formValue.target"
                    :options="targetOptions"
                    placeholder="请选择跳转方式"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="访问策略" path="allowVisitGroups">
                  <n-select
                    v-model:value="formValue.allowVisitGroups"
                    :options="visitGroupOptions"
                    placeholder="请选择访问策略"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="权重" path="weigh">
                  <n-input-number
                    v-model:value="formValue.weigh"
                    :min="0"
                    class="channel-full-width"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="状态" path="status">
                  <n-select
                    v-model:value="formValue.status"
                    :options="dict.getOptionUnRef('sys_normal_disable')"
                    placeholder="请选择状态"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1 640:2">
                <n-form-item label="SEO标题" path="seotitle">
                  <n-input placeholder="请输入SEO标题" v-model:value="formValue.seotitle" />
                </n-form-item>
              </n-gi>
              <n-gi span="1 640:2">
                <n-form-item label="关键词" path="keywords">
                  <n-input
                    placeholder="请输入关键词，多个用逗号分隔"
                    v-model:value="formValue.keywords"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1 640:2">
                <n-form-item label="描述" path="description">
                  <n-input
                    type="textarea"
                    placeholder="请输入描述"
                    v-model:value="formValue.description"
                    :rows="3"
                  />
                </n-form-item>
              </n-gi>
            </n-grid>
          </n-form>
        </n-spin>
      </n-scrollbar>
      <template #action>
        <n-space>
          <n-button @click="requestClose" :disabled="formBtnLoading">取消</n-button>
          <n-button
            type="info"
            :disabled="loading || !detailLoaded"
            :loading="formBtnLoading"
            @click="confirmForm"
            >确定</n-button
          >
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script lang="ts" setup>
  import { useDictStore } from '@/store/modules/dict';
  import { Edit, View, PageView } from '@/api/web/channel';
  import {
    State,
    newState,
    treeOption,
    loadTreeOption,
    channelTypeOptions,
    modelOptions,
    targetOptions,
    visitGroupOptions,
    loadOptions,
  } from './model';
  import { computed, nextTick, ref, watch } from 'vue';
  import Editor from '@/components/Editor/editor.vue';
  import { cloneDeep, isEqual } from 'lodash-es';
  import { createChannelRules, normalizeChannelType, channelRoutePreview } from './channelForm';
  import { useMediaQuery } from '@vueuse/core';
  import { useDialog, useMessage } from 'naive-ui';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const isNarrowViewport = useMediaQuery('(max-width: 767px)');
  const dict = useDictStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const dialog = useDialog();
  const initialValue = ref(newState(null));
  const detailLoaded = ref(false);
  const loadError = ref('');
  const editorKey = ref(0);
  const needsModel = computed(() => ['cover', 'list'].includes(formValue.value.type));
  const rules = computed(() => createChannelRules(formValue.value));
  const routePreview = computed(() => channelRoutePreview(formValue.value));
  let requestId = 0;
  let legacyModel = '';
  let initializing = false;
  let legacyTemplate = '';
  let pageTemplate = 'default';

  watch(
    () => formValue.value.type,
    (type, previousType) => {
      if (initializing) return;
      if (['cover', 'list'].includes(previousType)) {
        legacyModel = formValue.value.model;
        legacyTemplate = formValue.value.template;
      }
      if (previousType === 'page') pageTemplate = formValue.value.template || 'default';
      if (type === 'page') {
        formValue.value.content ??= '';
        formValue.value.template = pageTemplate;
        normalizeChannelType(formValue.value);
      } else if (type === 'link') {
        normalizeChannelType(formValue.value);
      } else if (previousType === 'page' || previousType === 'link') {
        formValue.value.model = legacyModel;
        formValue.value.template = legacyTemplate;
      }
      formRef.value?.restoreValidation?.();
    },
    { flush: 'sync' }
  );

  function onUpdateShow(value: boolean) {
    if (!value) requestClose();
  }

  function requestClose() {
    if (formBtnLoading.value) return;
    if (!detailLoaded.value || isEqual(formValue.value, initialValue.value)) return closeForm();
    dialog.warning({
      title: '放弃修改？',
      content: '频道设置尚未保存，关闭后将丢失修改。',
      positiveText: '放弃修改',
      negativeText: '继续编辑',
      onPositiveClick: closeForm,
    });
  }

  function confirmForm(e) {
    e.preventDefault();
    if (loading.value || formBtnLoading.value || !detailLoaded.value) return;
    formRef.value.validate((errors) => {
      if (!errors) {
        formBtnLoading.value = true;
        const payload = cloneDeep(formValue.value);
        if (
          payload.type !== 'page' ||
          (payload.id > 0 && payload.content === initialValue.value.content)
        ) {
          delete payload.content;
        }
        Edit(payload)
          .then((_res) => {
            message.success('操作成功');
            closeForm();
            emit('reloadTable');
          })
          .finally(() => {
            formBtnLoading.value = false;
          });
      } else {
        message.error('请填写完整信息');
      }
    });
  }

  function closeForm() {
    requestId++;
    showModal.value = false;
    loading.value = false;
  }

  async function setFormValue(state: State | null) {
    if (state && state.id > 0 && state.type === 'page' && typeof state.content !== 'string') {
      throw new Error('单页正文未加载');
    }
    const currentRequest = requestId;
    initializing = true;
    formValue.value = newState(state);
    if (formValue.value.type === 'page') formValue.value.content ??= '';
    normalizeChannelType(formValue.value);
    legacyModel = needsModel.value ? formValue.value.model : '';
    legacyTemplate = needsModel.value ? formValue.value.template : '';
    pageTemplate = formValue.value.type === 'page' ? formValue.value.template : 'default';
    editorKey.value++;
    initializing = false;
    detailLoaded.value = true;
    await nextTick();
    if (currentRequest !== requestId) return;
    // 编辑器挂载会规范化 HTML，以初始化后的值作为未修改基线。
    initialValue.value = cloneDeep(formValue.value);
    formRef.value?.restoreValidation?.();
  }

  async function openModal(state: State) {
    const currentRequest = ++requestId;
    showModal.value = true;
    detailLoaded.value = false;
    loadError.value = '';
    // 加载失败时也保留正在编辑的记录，避免误显示为添加栏目。
    initializing = true;
    formValue.value = newState(state);
    initializing = false;
    loadTreeOption();
    loadOptions();
    if (!state || state.id < 1) {
      await setFormValue(state);
      return;
    }
    loading.value = true;
    let phase = 'detail';
    try {
      let detail = await View({ id: state.id });
      if (currentRequest !== requestId) return;
      if (!detail || detail.id !== state.id) throw new Error('频道详情不存在或记录不匹配');
      if (detail.type === 'page' && typeof detail.content !== 'string') {
        phase = 'content';
        // 兼容尚未在详情中返回正文的后端，仅使用独立只读接口补取。
        const page = await PageView({ id: state.id });
        if (currentRequest !== requestId) return;
        if (typeof page?.content !== 'string') throw new Error('单页正文未加载');
        detail = { ...detail, content: page.content };
      }
      phase = 'form';
      await setFormValue(detail);
    } catch (error) {
      if (currentRequest !== requestId) return;
      detailLoaded.value = false;
      const reason = error instanceof Error ? error.message : '';
      loadError.value =
        phase === 'content'
          ? '单页正文未加载，请更新/重启后端后重试；若仍失败，请检查单页正文读取权限。'
          : phase === 'form'
            ? '频道编辑器初始化失败，请刷新页面后重试。'
            : `频道信息加载失败${reason ? `：${reason}` : '，请关闭后重试'}`;
      message.error(loadError.value);
    } finally {
      if (currentRequest === requestId) loading.value = false;
    }
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  :global(.n-dialog.n-modal.channel-modal) {
    width: 860px;
    max-width: calc(100vw - 32px);
  }
  .channel-scrollbar {
    max-height: 80vh;
  }
  .channel-full-width {
    width: 100%;
  }
  .channel-editor {
    width: 100%;
    min-width: 0;
    --rich-editor-min-height: 320px;
  }
  .channel-hint {
    margin-bottom: 20px;
  }
</style>
