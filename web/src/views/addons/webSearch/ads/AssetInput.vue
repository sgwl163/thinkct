<template>
  <n-space align="center">
    <n-image
      v-if="value && !imageFailed"
      :src="imageUrl"
      width="72"
      height="72"
      object-fit="cover"
      class="asset-preview"
      :on-error="handleImageError"
    />
    <n-text v-if="value" class="asset-path break-all">{{ value }}</n-text>
    <n-text v-if="value && imageFailed" depth="3">图片暂不可预览</n-text>
    <template v-if="!readonly">
      <n-button @click="upload.openModal()">上传图片</n-button>
      <n-button v-if="value" @click="emit('update:value', '')">移除</n-button>
      <FileUpload
        ref="upload"
        upload-type="image"
        accept=".png,.jpg,.jpeg,.webp"
        :max-upload="1"
        width="min(600px,96vw)"
        :finish-call="finish"
      />
    </template>
  </n-space>
</template>
<script setup lang="ts">
  import { computed, ref, watch } from 'vue';
  import { useGlobSetting } from '@/hooks/setting';
  import FileUpload from '@/components/FileChooser/src/Upload.vue';
  import type { Attachment } from '@/components/FileChooser/src/model';

  const props = defineProps<{ value: string; readonly?: boolean }>();
  const emit = defineEmits<{ 'update:value': [value: string] }>();
  const upload = ref();
  const { imgUrl } = useGlobSetting();
  const imageFailed = ref(false);
  const imageUrl = computed(() => {
    if (!props.value) return '';
    if (/^(?:https?:)?\/\//i.test(props.value)) return props.value;
    const path = props.value.replace(/^\/+/, '');
    const base = imgUrl?.trim();
    return base ? `${base.replace(/\/+$/, '')}/${path}` : `/${path}`;
  });

  watch(
    () => props.value,
    () => {
      imageFailed.value = false;
    }
  );

  function handleImageError() {
    imageFailed.value = true;
  }

  function finish(file: Attachment, success: boolean) {
    if (!success || !file.fileUrl) return;
    imageFailed.value = false;
    emit('update:value', file.fileUrl);
  }
</script>
<style scoped>
  .asset-preview {
    flex: 0 0 72px;
    overflow: hidden;
    border-radius: 4px;
  }
  .asset-path {
    max-width: 220px;
    overflow-wrap: anywhere;
  }
</style>
