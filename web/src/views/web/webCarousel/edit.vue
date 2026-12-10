<template>
  <div>
    <n-modal
      v-model:show="showModal"
      :mask-closable="false"
      :show-icon="false"
      preset="dialog"
      transform-origin="center"
      :title="formValue.id > 0 ? '编辑站点轮播 #' + formValue.id : '添加站点轮播'"
      :style="{
        width: dialogWidth,
      }"
    >
      <n-scrollbar style="max-height: 87vh" class="pr-5">
        <n-spin :show="loading" description="请稍候...">
          <n-form
            ref="formRef"
            :model="formValue"
            :rules="rules"
            :label-placement="settingStore.isMobile ? 'top' : 'left'"
            :label-width="100"
            class="py-4"
          >
            <n-grid
              cols="1 s:1 m:1 l:1 xl:1 2xl:1"
              responsive="screen"
            >
              <n-gi span="1">
                <n-form-item label="标题" path="title">
                  <n-input
                    placeholder="请输入标题"
                    v-model:value="formValue.title"
                    />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="描述" path="description">
                  <n-input
                    type="textarea"
                    placeholder="请输入轮播描述"
                    v-model:value="formValue.description"
                    :rows="3"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="按钮文字" path="ctaText">
                  <n-input
                    placeholder="请输入按钮文字"
                    v-model:value="formValue.ctaText"
                    />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="按钮链接" path="ctaLink">
                  <n-input
                    placeholder="请输入按钮链接，如 /products 或 https://example.com"
                    v-model:value="formValue.ctaLink"
                    />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="配色主题" path="color">
                  <n-input
                    placeholder="请输入配色主题"
                    v-model:value="formValue.color"
                    />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="图片" path="image">
                  <UploadImage :maxNumber="1" v-model:value="formValue.image" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="图片替代文本" path="alt">
                  <n-input
                    placeholder="请输入图片替代文本"
                    v-model:value="formValue.alt"
                    />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="图片宽高比" path="aspectRatio">
                  <n-input
                    placeholder="请输入图片宽高比"
                    v-model:value="formValue.aspectRatio"
                    />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="是否显示标题内容" path="showTitle">
                  <n-switch v-model:value="formValue.showTitle" :checked-value="1" :unchecked-value="0" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="排序" path="sort">
                  <n-input-number
                    class="w-[200px] max-w-full"
                    placeholder="请输入排序"
                    v-model:value="formValue.sort"
                    />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="状态" path="status">
                  <div class="w-[200px] max-w-full">
                    <n-select v-model:value="formValue.status" :options="dict.getOptionUnRef('sys_normal_disable')" />
                  </div>
                </n-form-item>
              </n-gi>
            </n-grid>
          </n-form>
        </n-spin>
      </n-scrollbar>
      <template #action>
        <n-space>
          <n-button @click="closeForm">
            取消
          </n-button>
          <n-button type="info" :loading="formBtnLoading" :disabled="!isFormValid" @click="confirmForm">
            确定
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>
<script lang="ts" setup>
  import { useDictStore } from '@/store/modules/dict';
  import { Edit, View, MaxSort } from '@/api/web/webCarousel';
  import { State, newState, rules } from './model';
  import UploadImage from '@/components/Upload/uploadImage.vue';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const dict = useDictStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const dialogWidth = computed(() => {
    return adaModalWidth(840);
  });
  const isFormValid = ref(true);

  // 提交表单
  function confirmForm(e) {
    e.preventDefault();
    formRef.value.validate((errors) => {
      if (!errors) {
        formBtnLoading.value = true;
        Edit(formValue.value)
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

  // 关闭表单
  function closeForm() {
    showModal.value = false;
    loading.value = false;
  }

  // 打开模态框
  function openModal(state: State) {
    showModal.value = true;
    
    // 新增
    if (!state || state.id < 1) {
      formValue.value = newState(state);
      
      loading.value = true;
      MaxSort()
        .then((res) => {
          formValue.value.sort = res.sort;
        })
        .finally(() => {
          loading.value = false;
        });
      return;
    }

    // 编辑
    loading.value = true;
    View({ id: state.id })
      .then((res) => {
        formValue.value = res;
      })
      .finally(() => {
        loading.value = false;
      });
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less"></style>