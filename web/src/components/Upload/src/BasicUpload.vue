<template>
  <div>
    <div class="w-full">
      <div class="upload" :class="{ 'upload-dark': getDarkTheme }">
        <div class="upload-card">
          <!--图片列表-->
          <div
            class="upload-card-item"
            :style="getCSSProperties"
            v-for="(item, index) in imgList"
            :key="`img_${index}`"
          >
            <div class="upload-card-item-info">
              <div class="img-box">
                <template v-if="fileType === 'image'">
                  <img :src="item" @error="errorImg($event)" />
                </template>
                <template v-else>
                  <n-avatar :style="fileAvatarCSS">{{ getFileExt(item) }}</n-avatar>
                </template>
              </div>
              <div class="img-box-actions">
                <template v-if="fileType === 'image'">
                  <n-icon size="18" class="mx-2 action-icon" @click="preview(item)">
                    <EyeOutlined />
                  </n-icon>
                </template>
                <template v-else>
                  <n-icon size="18" class="mx-2 action-icon" @click="download(item)">
                    <CloudDownloadOutlined />
                  </n-icon>
                </template>
                <n-icon size="18" class="mx-2 action-icon" @click="remove(index)">
                  <DeleteOutlined />
                </n-icon>
              </div>
            </div>
            <div v-if="$slots['item-footer']" class="upload-card-item-footer">
              <slot
                name="item-footer"
                v-bind="{ index, moveToFront: () => moveToFront(index) }"
              ></slot>
            </div>
          </div>

          <!--上传图片-->
          <div
            class="upload-card-item upload-card-item-select-picture"
            :style="getCSSProperties"
            v-show="imgList.length < maxNumber"
          >
            <n-upload
              v-bind="$props"
              :file-list-style="{ display: 'none' }"
              @before-upload="beforeUpload"
              @change="handleChange"
              @error="handleError"
              @finish="finish"
            >
              <div class="flex flex-col justify-center">
                <n-icon size="18" class="m-auto">
                  <PlusOutlined />
                </n-icon>
                <span class="upload-title">{{ uploadTitle }}</span>
              </div>
            </n-upload>
          </div>
        </div>
      </div>

      <!--上传图片-->
      <n-space>
        <n-alert title="提示" type="info" v-if="helpText" class="flex w-full">
          {{ helpText }}
        </n-alert>
      </n-space>
    </div>

    <Preview ref="previewRef" />
  </div>
</template>

<script lang="ts">
  import { computed, defineComponent, onBeforeUnmount, ref, watch } from 'vue';
  import type { UploadFileInfo, UploadOnChange, UploadOnFinish } from 'naive-ui';
  import { EyeOutlined, DeleteOutlined, PlusOutlined, CloudDownloadOutlined } from '@vicons/antd';
  import { basicProps } from './props';
  import { useMessage, useDialog } from 'naive-ui';
  import Preview from '@/components/FileChooser/src/Preview.vue';
  import { ResultEnum } from '@/enums/httpEnum';
  import componentSetting from '@/settings/componentSetting';
  import { useGlobSetting } from '@/hooks/setting';
  import { isArray, isJsonString, isNullOrUnDef, isUrl } from '@/utils/is';
  import { getFileExt } from '@/utils/urlUtils';
  import { errorImg } from '@/utils/hotgo';
  import { useDesignSetting } from '@/hooks/setting/useDesignSetting';
  const globSetting = useGlobSetting();

  export default defineComponent({
    name: 'BasicUpload',

    components: { EyeOutlined, DeleteOutlined, PlusOutlined, CloudDownloadOutlined },
    props: {
      ...basicProps,
    },
    emits: ['uploadChange', 'delete', 'uploading-change'],
    setup(props, { emit }) {
      const getCSSProperties = computed(() => {
        return {
          width: `${props.width}px`,
          height: `${props.height}px`,
        };
      });

      const previewRef = ref();
      const { getDarkTheme } = useDesignSetting();
      const message = useMessage();
      const dialog = useDialog();
      const uploadTitle = ref(props.fileType === 'image' ? '上传图片' : '上传附件');
      const maxNumber = computed(() => {
        return props.maxNumber;
      });
      const fileAvatarCSS = computed(() => {
        return {
          '--n-merged-size': `var(--n-avatar-size-override, ${props.width * 0.8}px)`,
          '--n-font-size': `18px`,
        };
      });

      const imgList = ref<string[]>([]);
      const pendingIds = new Set<string>();
      let active = true;
      onBeforeUnmount(() => {
        active = false;
        pendingIds.clear();
      });

      watch(() => (props.maxNumber === 1 ? props.value : props.values), loadValue, {
        immediate: true,
        deep: true,
      });

      function loadValue(value: unknown) {
        if (typeof value === 'string' && isJsonString(value)) {
          value = JSON.parse(value);
        }
        const data = isArray(value) ? value : [value];
        imgList.value = data
          .filter((item): item is string => typeof item === 'string' && item !== '')
          .map(getImgUrl);
      }

      function emitValue() {
        emit('uploadChange', props.maxNumber === 1 ? (imgList.value[0] ?? '') : [...imgList.value]);
      }

      function moveToFront(index: number) {
        if (pendingIds.size || index < 1 || index >= imgList.value.length) return;
        const [image] = imgList.value.splice(index, 1);
        imgList.value.unshift(image);
        emitValue();
      }

      //预览
      function preview(url: string) {
        previewRef.value.openPreview(url);
      }

      //下载
      function download(url: string) {
        window.open(url);
      }

      function remove(index: number) {
        const url = imgList.value[index];
        dialog.info({
          title: '提示',
          content: '你确定要删除吗？',
          positiveText: '确定',
          negativeText: '取消',
          onPositiveClick: () => {
            if (!active || imgList.value[index] !== url) return;
            imgList.value.splice(index, 1);
            emitValue();
            emit('delete', [...imgList.value]);
          },
        });
      }

      //组装完整图片地址
      function getImgUrl(url: string): string {
        const { imgUrl } = globSetting;
        return isUrl(url) ? url : `${imgUrl}${url}`;
      }

      function checkFileType(map: string[], fileType: string) {
        if (isNullOrUnDef(map)) {
          return true;
        }
        return map.includes(fileType);
      }

      //上传之前
      function beforeUpload({ file }: { file: UploadFileInfo }) {
        const fileInfo = file.file;
        if (!active || !fileInfo) return false;
        // Reserve space before Naive UI adds the files from a single selection to its queue.
        if (imgList.value.length + pendingIds.size >= props.maxNumber) {
          message.warning(`最多可上传 ${props.maxNumber} 个文件`);
          return false;
        }
        // 设置最大值，则判断
        if (props.maxSize && fileInfo.size / 1024 / 1024 >= props.maxSize) {
          message.error(`上传文件最大值不能超过${props.maxSize}M`);
          return false;
        }

        // 设置类型,则判断
        const fileType =
          props.fileType === 'image'
            ? componentSetting.upload.imageType
            : componentSetting.upload.fileType;
        if (!checkFileType(fileType, fileInfo.type)) {
          console.log('checkFileType fileInfo.type:' + fileInfo.type);
          message.error(`只能上传文件类型为${fileType.join(',')}`);
          return false;
        }

        pendingIds.add(file.id);
        if (pendingIds.size === 1) emit('uploading-change', true);
        return true;
      }

      function settle(id: string) {
        if (pendingIds.delete(id) && pendingIds.size === 0) emit('uploading-change', false);
      }

      const handleChange: UploadOnChange = ({ file }) => {
        if (file.status === 'removed' || file.status === 'error') settle(file.id);
      };

      function handleError({ file }: { file: UploadFileInfo }) {
        if (!pendingIds.has(file.id)) return;
        message.error(`「${file.name}」上传失败，请重试`);
        settle(file.id);
      }

      const finish: UploadOnFinish = ({ file, event }) => {
        if (!pendingIds.has(file.id)) return;
        try {
          const res = JSON.parse((event?.target as XMLHttpRequest | null)?.responseText ?? '');
          const { infoField, imgField } = componentSetting.upload.apiSetting;
          const url = res?.[infoField]?.[imgField];
          if (res?.code === ResultEnum.SUCCESS && typeof url === 'string' && url) {
            imgList.value.push(getImgUrl(url));
            emitValue();
          } else {
            message.error(res?.msg || res?.message || '上传失败，请重试');
          }
        } catch {
          message.error('无法读取上传结果，请重试');
        } finally {
          settle(file.id);
        }
      };

      return {
        errorImg,
        imgList,
        finish,
        handleChange,
        handleError,
        preview,
        download,
        remove,
        moveToFront,
        beforeUpload,
        getCSSProperties,
        uploadTitle,
        fileAvatarCSS,
        getFileExt,
        Preview,
        previewRef,
        maxNumber,
        getDarkTheme,
      };
    },
  });
</script>

<style lang="less">
  .n-upload {
    width: auto; /**  居中 */
  }

  .upload {
    width: 100%;
    overflow: hidden;

    &-card {
      width: auto;
      height: auto;
      display: flex;
      flex-wrap: wrap;
      align-items: center;

      &-item {
        margin: 0 8px 8px 0;
        position: relative;
        padding: 8px;
        border: 1px solid #d9d9d9;
        border-radius: 2px;
        display: flex;
        justify-content: center;
        flex-direction: column;
        align-items: center;

        &:hover {
          background: 0 0;

          .upload-card-item-info::before {
            opacity: 1;
          }

          &-info::before {
            opacity: 1;
          }
        }

        &-footer {
          flex: none;
          margin-block-start: 4px;
        }

        &-info {
          min-height: 0;
          position: relative;
          height: 100%;
          padding: 0;
          overflow: hidden;

          &:hover {
            .img-box-actions {
              opacity: 1;
            }
          }

          &::before {
            position: absolute;
            z-index: 1;
            width: 100%;
            height: 100%;
            background-color: rgba(0, 0, 0, 0.5);
            opacity: 0;
            transition: all 0.3s;
            content: ' ';
          }

          .img-box {
            position: relative;
            //padding: 8px;
            //border: 1px solid #d9d9d9;
            border-radius: 2px;
          }

          .img-box-actions {
            position: absolute;
            top: 50%;
            left: 50%;
            z-index: 10;
            white-space: nowrap;
            transform: translate(-50%, -50%);
            opacity: 0;
            transition: all 0.3s;
            display: flex;
            align-items: center;
            justify-content: space-between;

            &:hover {
              background: 0 0;
            }

            .action-icon {
              color: rgba(255, 255, 255, 0.85);

              &:hover {
                cursor: pointer;
                color: #fff;
              }
            }
          }
        }
      }

      &-item-select-picture {
        border: 1px dashed #d9d9d9;
        border-radius: 2px;
        cursor: pointer;
        background: #fafafa;
        color: #666;

        .upload-title {
          color: #666;
        }
      }
    }

    // 暗色取 Naive UI 暗色主题的边框、底色和次要文字色。
    &-dark &-card-item {
      border-color: rgba(255, 255, 255, 0.24);
    }

    &-dark &-card-item-select-picture {
      background: rgba(255, 255, 255, 0.06);
      color: rgba(255, 255, 255, 0.52);

      .upload-title {
        color: rgba(255, 255, 255, 0.52);
      }
    }
  }
</style>
