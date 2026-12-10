<template>
  <BasicUpload
    :action="`${uploadUrl}${urlPrefix}/upload/file`"
    :headers="uploadHeaders"
    :data="{ type: 0 }"
    name="file"
    :width="100"
    :height="100"
    :maxNumber="maxNumber"
    :helpText="helpText"
    :multiple="multiple && maxNumber > 1"
    @uploadChange="uploadChange"
    @uploading-change="emit('uploading-change', $event)"
    v-model:value="image"
    v-model:values="images"
  >
    <template v-if="$slots['item-footer']" #item-footer="item">
      <slot name="item-footer" v-bind="item"></slot>
    </template>
  </BasicUpload>
</template>

<script lang="ts" setup>
  import { onMounted, reactive, ref, unref, watch } from 'vue';
  import { BasicUpload } from '@/components/Upload';
  import { useGlobSetting } from '@/hooks/setting';
  import { useUserStoreWidthOut } from '@/store/modules/user';

  export interface Props {
    value: string | string[] | null;
    maxNumber: number;
    helpText?: string;
    multiple?: boolean;
  }

  const emit = defineEmits<{
    'update:value': [value: string | string[]];
    'uploading-change': [uploading: boolean];
  }>();
  const props = withDefaults(defineProps<Props>(), { value: '', maxNumber: 1, helpText: '' });
  const image = ref<string>('');
  const images = ref<string[]>([]);
  const globSetting = useGlobSetting();
  const urlPrefix = globSetting.urlPrefix || '';
  const { uploadUrl } = globSetting;
  const useUserStore = useUserStoreWidthOut();
  const uploadHeaders = reactive({
    Authorization: useUserStore.token,
    uploadType: 'image',
  });

  function uploadChange(list: string | string[]) {
    if (props.maxNumber === 1) {
      image.value = unref(list as string);
      emit('update:value', image.value);
    } else {
      images.value = unref(list as string[]);
      emit('update:value', images.value);
    }
  }

  function loadImage() {
    if (props.maxNumber === 1) {
      image.value = props.value as string;
    } else {
      images.value = props.value as string[];
    }
  }

  watch(
    () => props.value,
    () => {
      loadImage();
    },
    {
      immediate: true,
      deep: true,
    }
  );

  onMounted(async () => {
    loadImage();
  });
</script>

<style lang="less"></style>
