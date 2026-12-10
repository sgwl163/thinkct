<template>
  <div>
    <n-modal
      :show="showModal"
      @update:show="(value) => { if (!value) requestClose(); }"
      :mask-closable="false"
      :show-icon="false"
      preset="dialog"
      transform-origin="center"
      :title="formValue.id > 0 ? '编辑文章 #' + formValue.id : '添加文章'"
      :style="{ width: dialogWidth }"
    >
      <n-scrollbar style="max-height: 87vh" class="pr-5">
        <n-spin :show="loading" description="请稍候...">
          <n-form
            :key="editSession"
            ref="formRef"
            :model="formValue"
            :rules="rules"
            :disabled="loading || formBtnLoading"
            :label-placement="settingStore.isMobile ? 'top' : 'left'"
            :label-width="90"
            class="py-4"
          >
            <div class="edit-layout">
              <!-- 左栏：主要内容 60% -->
              <div class="edit-col-main">
                <!-- 基础信息 -->
                <div class="section-block">
                  <div class="section-title">基础信息</div>
                  <n-grid :cols="2" :x-gap="16">
                    <n-gi :span="2">
                      <n-form-item label="文章标题" path="title">
                        <n-input-group>
                          <n-input placeholder="请输入文章标题" v-model:value="formValue.title" :style="{
                            fontWeight: isBold ? 'bold' : 'normal',
                            color: titleColor || 'inherit'
                          }" />
                          <n-button :type="isBold ? 'primary' : 'default'" @click="toggleBold">
                            粗
                          </n-button>
                          <div style="width: 39px;height: 32px;">
                            <n-color-picker v-model:value="titleColor" style="width: 45px;" :modes="['hex']" :show-alpha="false" :render-label="() => ''" />
                          </div>
                        </n-input-group>
                      </n-form-item>
                    </n-gi>
                    <n-gi :span="2">
                      <n-form-item label="所属频道" path="channelId">
                        <n-tree-select
                          v-model:value="formValue.channelId"
                          :options="channelOptions"
                          key-field="id"
                          label-field="name"
                          children-field="children"
                          placeholder="请选择所属频道"
                          style="width: 100%"
                          clearable
                        />
                      </n-form-item>
                    </n-gi>
                    <n-gi :span="2">
                      <n-form-item label="副频道" path="channelIds">
                        <n-tree-select
                          :value="channelIdsArray"
                          :options="secondaryChannelOptions"
                          key-field="id"
                          label-field="name"
                          children-field="children"
                          placeholder="请选择副频道（可多选）"
                          style="width: 100%"
                          multiple
                          clearable
                          @update:value="onChannelIdsChange"
                        />
                      </n-form-item>
                    </n-gi>
                    <n-gi :span="2">
                      <n-form-item label="文章图集" path="images">
                        <UploadImage
                          class="w-full"
                          :value="imagesArray"
                          :max-number="20"
                          multiple
                          @update:value="onImagesChange"
                          @uploading-change="galleryUploading = $event"
                        >
                          <template #item-footer="{ index, moveToFront }">
                            <n-tag v-if="index === 0" size="small" :type="hasLegacyCover ? 'default' : 'info'">
                              {{ hasLegacyCover ? '图集首图' : '前台封面' }}
                            </n-tag>
                            <n-button v-else text size="tiny" :disabled="loading || formBtnLoading || galleryUploading" @click="moveToFront()">
                              移到首位
                            </n-button>
                          </template>
                        </UploadImage>
                        <template #feedback>
                          选填，最多 20 张。{{ hasLegacyCover ? '前台仍使用已有封面。' : '前台使用图集首图作为封面。' }}
                        </template>
                      </n-form-item>
                    </n-gi>
                  </n-grid>
                </div>

                <!-- 文章内容 -->
                <div class="section-block">
                  <div class="section-title">文章内容</div>
                  <n-form-item :show-label="false" path="content">
                    <Editor class="article-content-editor" v-model:value="formValue.content" />
                  </n-form-item>
                </div>

              </div>

              <!-- 右栏：辅助设置 40% -->
              <div class="edit-col-side">
                <!-- 发布设置 -->
                <div class="section-block">
                  <div class="section-title">发布设置</div>
                  <n-form-item label="标志" path="flag">
                    <n-select
                      :value="flagArray"
                      :options="articleFlagOptions"
                      placeholder="请选择标志（可多选）"
                      multiple
                      clearable
                      @update:value="onFlagChange"
                    />
                  </n-form-item>
                  <n-form-item label="状态" path="status">
                    <n-select
                      v-model:value="formValue.status"
                      :options="articleStatusOptions"
                      placeholder="请选择状态"
                    />
                  </n-form-item>
                  <n-form-item label="发布时间" path="publishTime">
                    <n-date-picker
                      v-model:value="formValue.publishTime"
                      type="datetime"
                      clearable
                      placeholder="留空则发布时自动设为当前时间"
                      style="width: 100%"
                    />
                  </n-form-item>
                  <n-form-item label="权重" path="weigh">
                    <n-input-number v-model:value="formValue.weigh" :min="0" style="width: 100%" />
                  </n-form-item>
                </div>

                <!-- SEO 优化 -->
                <div class="section-block">
                  <div class="section-title">SEO 优化</div>
                  <n-form-item label="SEO标题" path="seotitle">
                    <n-input placeholder="请输入SEO标题" v-model:value="formValue.seotitle" />
                  </n-form-item>
                  <n-form-item label="关键词" path="keywords">
                    <n-input placeholder="多个关键词用逗号分隔" v-model:value="formValue.keywords" />
                  </n-form-item>
                  <n-form-item label="描述" path="description">
                    <n-input
                      type="textarea"
                      placeholder="请输入描述"
                      v-model:value="formValue.description"
                      :rows="3"
                    />
                  </n-form-item>
                  <n-form-item label="标签" path="tags">
                    <n-select
                      :value="tagsArray"
                      :options="tagsOptions"
                      placeholder="请选择标签或输入新标签（按回车添加）"
                      multiple
                      clearable
                      filterable
                      tag
                      @update:value="onTagsChange"
                    />
                  </n-form-item>
                </div>

                <!-- 其他设置 -->
                <div class="section-block">
                  <div class="section-title">其他设置</div>
                  <n-form-item label="浏览数" path="views">
                    <n-input-number v-model:value="formValue.views" :min="0" style="width: 100%" />
                  </n-form-item>
                  <n-form-item label="评论数" path="comments">
                    <n-input-number v-model:value="formValue.comments" :min="0" style="width: 100%" />
                  </n-form-item>
                  <n-form-item label="点赞数" path="likes">
                    <n-input-number v-model:value="formValue.likes" :min="0" style="width: 100%" />
                  </n-form-item>
                  <n-form-item label="踩数" path="dislikes">
                    <n-input-number v-model:value="formValue.dislikes" :min="0" style="width: 100%" />
                  </n-form-item>
                  <n-form-item label="自定义名称" path="diyname">
                    <n-input placeholder="请输入自定义名称（用于URL链接）" v-model:value="formValue.diyname" />
                  </n-form-item>
                  <n-form-item label="外部链接" path="url">
                    <n-input placeholder="请输入外部链接URL" v-model:value="formValue.url" />
                  </n-form-item>
                  <n-form-item label="跳转方式" path="target">
                    <n-select
                      v-model:value="formValue.target"
                      :options="targetOptions"
                      placeholder="请选择跳转方式"
                    />
                  </n-form-item>
                </div>
              </div>
            </div>
          </n-form>
        </n-spin>
      </n-scrollbar>
      <template #action>
        <n-space>
          <n-button @click="requestClose">取消</n-button>
          <n-button
            type="primary"
            :loading="formBtnLoading"
            :disabled="loading || galleryUploading"
            @click="confirmForm"
          >
            {{ galleryUploading ? '图片上传中…' : '保存' }}
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { cloneDeep, isEqual } from 'lodash-es';
  import { Edit, View } from '@/api/web/article';
  import { TreeOption as ChannelTreeOption } from '@/api/web/channel';
  import { List as TagsList, Edit as TagsEdit } from '@/api/web/tags';
  import { State, newState, rules, articleFlagOptions, articleStatusOptions, targetOptions } from './model';
  import Editor from '@/components/Editor/editor.vue';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { useDialog, useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';
  import { parseImageList } from '@/utils/urlUtils';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const dialog = useDialog();
  const initialValue = ref<State>(newState(null));
  const settingStore = useProjectSettingStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const editSession = ref(0);
  const galleryUploading = ref(false);
  const dialogWidth = computed(() => adaModalWidth(1400));

  // 频道树选项
const channelOptions = ref<any[]>([]);
function loadChannelOptions() {
  ChannelTreeOption({ model: 'article' }).then((res) => {
    channelOptions.value = res || [];
  });
}
loadChannelOptions();

  // 副频道：逗号字符串 <-> 数字数组互转
  const channelIdsArray = computed<number[]>(() => {
    const v = formValue.value.channelIds;
    if (!v) return [];
    return v.split(',').map((s) => Number(s.trim())).filter(Boolean);
  });
  function onChannelIdsChange(list: number[] | null) {
    formValue.value.channelIds = [...new Set(list ?? [])]
      .filter((id) => id !== formValue.value.channelId)
      .join(',');
  }

  watch(() => formValue.value.channelId, () => {
    onChannelIdsChange(channelIdsArray.value);
  }, { flush: 'sync' });

  const secondaryChannelOptions = computed(() => {
    const excludePrimary = (options: any[]): any[] => options.map((option) => ({
      ...option,
      disabled: option.disabled || option.id === formValue.value.channelId,
      ...(option.children ? { children: excludePrimary(option.children) } : {}),
    }));
    return excludePrimary(channelOptions.value);
  });

  // 标签选项
  const tagsOptions = ref<{ label: string; value: string }[]>([]);
  function loadTagsOptions() {
    TagsList({ page: 1, perPage: 200 }).then((res) => {
      tagsOptions.value = (res?.list || []).map((item: any) => ({
        label: item.name,
        value: item.name,
      }));
    });
  }
  loadTagsOptions();

  const hasLegacyCover = computed(() => parseImageList(formValue.value.image).length > 0);

  // 图集：字符串或 JSON 数组 <-> 数组互转
  const imagesArray = computed<string[]>(() => parseImageList(formValue.value.images));
  function onImagesChange(list: string | string[]) {
    formValue.value.images = parseImageList(list).join(',');
  }

  // 标志：逗号字符串 <-> 数组互转
  const flagArray = computed<string[]>(() => {
    const v = formValue.value.flag;
    if (!v) return [];
    return v.split(',').map((s) => s.trim()).filter(Boolean);
  });
  function onFlagChange(list: string[]) {
    formValue.value.flag = list ? list.join(',') : '';
  }

  // 标签：逗号字符串 <-> 数组互转
  const tagsArray = computed<string[]>(() => {
    const v = formValue.value.tags;
    if (!v) return [];
    return v.split(',').map((s) => s.trim()).filter(Boolean);
  });
  
  async function onTagsChange(list: string[]) {
    // 找出新增的标签 (不在当前 tagsOptions 里的)
    if (list && list.length > 0) {
      const existingValues = tagsOptions.value.map(t => t.value);
      const newTags = list.filter(tagName => !existingValues.includes(tagName));
      
      for (const newTag of newTags) {
        try {
          await TagsEdit({
            id: 0,
            name: newTag,
            status: 1,
            weigh: 10,
            type: 'default',
            innerChain: 0,
            documentCount: 0
          });
          tagsOptions.value.push({ label: newTag, value: newTag });
        } catch {
          message.error(`标签“${newTag}”创建失败，请重试`);
          return;
        }
      }
      if (newTags.length > 0) {
        loadTagsOptions(); // 重新加载标签列表
      }
    }
    formValue.value.tags = list ? list.join(',') : '';
  }

  function confirmForm(e) {
    e.preventDefault();
    if (loading.value || formBtnLoading.value || galleryUploading.value) return;
    const session = editSession.value;
    formRef.value.validate((errors) => {
      if (!showModal.value || session !== editSession.value || formBtnLoading.value || galleryUploading.value) return;
      if (!errors) {
        formBtnLoading.value = true;
        const submitData = cloneDeep(formValue.value);
        submitData.images = parseImageList(submitData.images).join(',');
        if (submitData.publishTime) {
          submitData.publishTime = Math.floor(submitData.publishTime / 1000);
        }
        Edit(submitData)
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

  function requestClose() {
    if (formBtnLoading.value) return;
    if (galleryUploading.value) {
      message.warning('请等待图片上传完成');
      return;
    }
    if (loading.value || isEqual(formValue.value, initialValue.value)) {
      closeForm();
      return;
    }
    dialog.warning({
      title: '放弃修改？',
      content: '当前内容尚未保存，关闭后将丢失修改。',
      positiveText: '放弃修改',
      negativeText: '继续编辑',
      onPositiveClick: closeForm,
    });
  }

  function closeForm() {
    showModal.value = false;
  }

  function openModal(state: State) {
    if (formBtnLoading.value) return;
    const session = ++editSession.value;
    galleryUploading.value = false;
    loading.value = false;
    showModal.value = true;
    if (!state || state.id < 1) {
      formValue.value = newState(state);
      initialValue.value = cloneDeep(formValue.value);
      return;
    }
    loading.value = true;
    View({ id: state.id })
      .then((res) => {
        if (!showModal.value || session !== editSession.value) return;
        // 后端返回的 publishTime 是 10 位时间戳（秒），前端组件需要 13 位（毫秒）
        if (res && res.publishTime) {
          if (String(res.publishTime).length === 10) {
            res.publishTime = res.publishTime * 1000;
          }
        }
        formValue.value = newState(res);
        onChannelIdsChange(channelIdsArray.value);
        initialValue.value = cloneDeep(formValue.value);
      })
      .finally(() => {
        if (showModal.value && session === editSession.value) loading.value = false;
      });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .edit-layout {
    display: grid;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
    gap: 0 24px;
    align-items: start;

    @media (max-width: 900px) {
      grid-template-columns: 1fr;
    }
  }

  .edit-col-main,
  .edit-col-side {
    min-width: 0;
  }

  .section-block {
    margin-bottom: 20px;
    border: 1px solid #efeff5;
    border-radius: 6px;
    padding: 16px 20px 4px;
  }

  .article-content-editor {
    height: 500px;
  }

  .section-title {
    font-size: 13px;
    font-weight: 600;
    color: #555;
    margin-bottom: 14px;
    padding-bottom: 10px;
    border-bottom: 1px solid #efeff5;
  }
</style>
