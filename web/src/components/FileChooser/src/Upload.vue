<template>
  <n-modal
    v-model:show="showFileModal"
    :show-icon="false"
    :mask-closable="false"
    preset="dialog"
    :style="{
      width: width,
    }"
    :title="'上传' + typeTag"
  >
    <n-upload
      multiple
      directory-dnd
      :action="`${uploadUrl}${urlPrefix}/upload/file`"
      :headers="uploadHeaders"
      :data="{ type: 0 }"
      @finish="finish"
      @error="handleError"
      name="file"
      :max="maxUpload"
      :accept="accept"
      :default-file-list="fileList"
      list-type="image"
    >
      <n-upload-dragger>
        <div style="margin-bottom: 12px">
          <n-icon size="48" :depth="3">
            <FileAddOutlined />
          </n-icon>
        </div>
        <n-text style="font-size: 16px"> 点击或者拖动{{ typeTag }}到该区域来上传</n-text>
        <n-p depth="3" style="margin: 8px 0 0 0"> 单次最多允许{{ maxUpload }}个{{ typeTag }}</n-p>
      </n-upload-dragger>
    </n-upload>
  </n-modal>
</template>

<script lang="ts" setup>
  import { computed, reactive, ref } from 'vue';
  import { FileAddOutlined } from '@vicons/antd';
  import { useUserStoreWidthOut } from '@/store/modules/user';
  import { useGlobSetting } from '@/hooks/setting';
  import { NModal, UploadFileInfo, useMessage } from 'naive-ui';
  import componentSetting from '@/settings/componentSetting';
  import { ResultEnum } from '@/enums/httpEnum';
  import { Attachment, FileType, getFileType } from '@/components/FileChooser/src/model';

  export interface Props {
    width?: string;
    maxUpload?: number;
    finishCall?: ((attachment: Attachment, success: boolean) => void) | null;
    uploadType?: FileType;
    accept?: string;
  }

  const props = withDefaults(defineProps<Props>(), {
    width: '60%',
    maxUpload: 20,
    finishCall: null,
    uploadType: 'default',
    accept: undefined,
  });

  const fileList = ref<UploadFileInfo[]>([]);
  const showFileModal = ref(false);
  const message = useMessage();
  const useUserStore = useUserStoreWidthOut();
  const globSetting = useGlobSetting();
  const { uploadUrl } = globSetting;
  const urlPrefix = globSetting.urlPrefix || '';
  const uploadHeaders = reactive({
    Authorization: useUserStore.token,
    uploadType: props.uploadType,
  });

  const typeTag = computed(() => {
    return getFileType(props.uploadType);
  });

  function handleError() {
    message.error('上传失败，请重试');
  }

  function finish({ event }: { event?: ProgressEvent }) {
    let res;
    try {
      res = JSON.parse((event?.target as XMLHttpRequest | null)?.responseText ?? '');
    } catch {
      handleError();
      return;
    }
    const result = res?.[componentSetting.upload.apiSetting.infoField] as Attachment | undefined;
    if (res?.code === ResultEnum.SUCCESS && result?.fileUrl) {
      fileList.value.push({
        id: result.md5,
        name: result.name,
        status: 'finished',
        type: result.naiveType,
      });

      message.success('上传' + result.name + '成功');
      if (props.finishCall !== null) {
        props.finishCall(result, true);
      }
    } else {
      message.error(res?.msg || res?.message || '上传失败');
      if (result) props.finishCall?.(result, false);
    }
  }

  function openModal() {
    showFileModal.value = true;
    fileList.value = [];
  }

  defineExpose({
    openModal,
  });
</script>
