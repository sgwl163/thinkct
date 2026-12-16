<template>
  <n-space align="center"
    ><n-text v-if="value" class="break-all">{{ value }}</n-text
    ><template v-if="!readonly"
      ><n-button @click="upload.openModal()">上传本地图片</n-button
      ><n-button v-if="value" @click="emit('update:value', '')">移除</n-button
      ><FileUpload
        ref="upload"
        upload-type="image"
        accept=".png,.jpg,.jpeg,.webp"
        :max-upload="1"
        width="min(600px,96vw)"
        :finish-call="finish" /></template
  ></n-space>
</template>
<script setup lang="ts">
  import { ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import FileUpload from '@/components/FileChooser/src/Upload.vue';
  import type { Attachment } from '@/components/FileChooser/src/model';
  import { localImage } from './model';
  defineProps<{ value: string; readonly?: boolean }>();
  const emit = defineEmits<{ 'update:value': [value: string] }>();
  const upload = ref();
  const message = useMessage();
  function finish(file: Attachment, success: boolean) {
    if (!success) return;
    const path = file.path || file.fileUrl;
    if (!localImage(path)) return message.error('请使用本地存储的图片，无法使用外链或异常路径');
    emit('update:value', path);
  }
</script>
