<template>
  <div :id="id" class="rich-editor" :class="{ 'rich-editor-dark': getDarkTheme }">
    <n-alert v-if="loadFailed" type="error" :show-icon="false">
      正文编辑器加载失败，请重新打开编辑窗口。
    </n-alert>
    <template v-else>
      <div
        class="rich-editor-toolbar"
        :class="{
          'rich-editor-hide-library': !canBrowseMedia,
          'rich-editor-hide-upload': !canUploadMedia,
        }"
      >
        <div ref="toolbarHost" />
      </div>
      <FileChooser
        v-if="editor && canBrowseMedia"
        :key="session"
        ref="imageChooser"
        :value="emptySelection"
        file-type="image"
        accept="image/*"
        :max-number="20"
        selection-only
        :allow-upload="canUploadMedia"
        @update:value="queuePending('image', $event)"
        @after-leave="insertPending('image')"
      >
        <template #trigger></template>
      </FileChooser>
      <FileChooser
        v-if="editor && canBrowseMedia"
        :key="`video-${session}`"
        ref="videoChooser"
        value=""
        file-type="video"
        accept="video/*"
        selection-only
        :allow-upload="canUploadMedia"
        @update:value="queuePending('video', $event)"
        @after-leave="insertPending('video')"
      >
        <template #trigger></template>
      </FileChooser>
      <div ref="editorHost" class="rich-editor-content" @drop.capture="blockImageDrop" />
    </template>
  </div>
</template>

<script lang="ts">
  import { Boot, i18nAddResources, type IDomEditor } from '@wangeditor/editor';

  i18nAddResources('zh-CN', { videoModule: { insertVideo: '网络视频' } });

  const imageMenuKey = 'hotgoInsertImage';
  const videoMenuKey = 'hotgoInsertVideo';
  // wangEditor 自带的图片图标，尺寸与颜色由原生工具栏样式控制。
  const imageIcon = `<svg viewBox="0 0 1024 1024" aria-hidden="true"><path d="M959.877 128l0.123 0.123v767.775l-0.123 0.122H64.102l-0.122-0.122V128.123l0.122-0.123h895.775zM960 64H64C28.795 64 0 92.795 0 128v768c0 35.205 28.795 64 64 64h896c35.205 0 64-28.795 64-64V128c0-35.205-28.795-64-64-64zM832 288.01c0 53.023-42.988 96.01-96.01 96.01s-96.01-42.987-96.01-96.01S682.967 192 735.99 192 832 234.988 832 288.01zM896 832H128V704l224.01-384 256 320h64l224.01-192z"/></svg>`;

  // 取 wangEditor 默认工具栏中的原生分组，复用其标题与图标。
  function nativeGroup(key: string) {
    const group = Boot.toolbarConfig.toolbarKeys?.find(
      (item) => typeof item !== 'string' && item.key === key
    );
    return typeof group === 'object' ? group : undefined;
  }

  function toolbarGroup(key: string, title: string, menuKeys: string[], iconSvg?: string) {
    return { key, title, iconSvg, ...nativeGroup(key), menuKeys };
  }

  // 菜单全局注册一次，行为由各编辑器 MENU_CONF 中的 canBrowse / openChooser 提供。
  function registerChooserMenu(key: string, title: string, iconSvg?: string) {
    try {
      Boot.registerMenu({
        key,
        // createEditor 只合并已注册默认配置的菜单，空配置才能让 MENU_CONF 对该菜单生效。
        config: {},
        factory: () => ({
          title,
          tag: 'button',
          iconSvg,
          getValue: () => '',
          isActive: () => false,
          isDisabled: (current) => !current.getMenuConfig(key).canBrowse?.(current),
          exec: (current) => current.getMenuConfig(key).openChooser?.(),
        }),
      });
    } catch {
      // 热更新重新执行模块时 key 已注册，沿用原有注册。
    }
  }

  registerChooserMenu(imageMenuKey, '选择图片', imageIcon);
  registerChooserMenu(videoMenuKey, '选择视频', nativeGroup('group-video')?.iconSvg);

  function withFullWidthTables<T extends IDomEditor>(editor: T): T {
    const { apply } = editor;
    let replayingHistory = false;

    // 撤销删除或重做编辑时，恢复表格原有宽度。
    for (const method of ['undo', 'redo'] as const) {
      const replay = editor[method];
      if (!replay) continue;
      editor[method] = () => {
        replayingHistory = true;
        try {
          replay();
        } finally {
          replayingHistory = false;
        }
      };
    }

    editor.apply = (operation) => {
      if (
        !replayingHistory &&
        operation.type === 'insert_node' &&
        'type' in operation.node &&
        operation.node.type === 'table'
      ) {
        operation = { ...operation, node: { ...operation.node, width: '100%' } };
      }
      apply(operation);
    };
    return editor;
  }

  if (!Boot.plugins.some((plugin) => plugin.name === withFullWidthTables.name)) {
    Boot.registerPlugin(withFullWidthTables);
  }
</script>

<script setup lang="ts">
  import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue';
  import { NAlert, useMessage, useThemeVars } from 'naive-ui';
  import {
    createEditor,
    createToolbar,
    DomEditor,
    SlateEditor,
    SlateRange,
    SlateTransforms,
  } from '@wangeditor/editor';
  import '@wangeditor/editor/dist/css/style.css';
  import FileChooser from '@/components/FileChooser/index.vue';
  import { useGlobSetting } from '@/hooks/setting';
  import { useDesignSetting } from '@/hooks/setting/useDesignSetting';
  import { usePermission } from '@/hooks/web/usePermission';
  import { http } from '@/utils/http/axios';
  import { isMediaUrl } from './content';

  type MediaKind = 'image' | 'video';
  type PointRef = ReturnType<typeof SlateEditor.pointRef>;

  const imageExtensions: Record<string, string> = {
    'image/png': 'png',
    'image/jpeg': 'jpg',
    'image/gif': 'gif',
    'image/webp': 'webp',
    'image/bmp': 'bmp',
    'image/tiff': 'tif',
  };
  const mediaNames: Record<MediaKind, string> = { image: '图片', video: '视频' };

  const props = defineProps<{
    value?: string | null;
    id?: string;
    disabled?: boolean;
    enableTextColor?: boolean;
  }>();
  const emit = defineEmits<{ 'update:value': [value: string] }>();
  const message = useMessage();
  const { uploadUrl, urlPrefix } = useGlobSetting();
  const { hasPermission } = usePermission();
  const { getDarkTheme } = useDesignSetting();
  const themeVars = useThemeVars();
  const canBrowseMedia = computed(() => hasPermission(['/attachment/list']));
  const canUploadMedia = computed(() => hasPermission(['/upload/file']));
  const emptySelection: string[] = [];
  const editorHost = ref<HTMLElement>();
  const toolbarHost = ref<HTMLElement>();
  const editor = shallowRef<IDomEditor>();
  const imageChooser = ref<InstanceType<typeof FileChooser>>();
  const videoChooser = ref<InstanceType<typeof FileChooser>>();
  const choosers = { image: imageChooser, video: videoChooser };
  const loadFailed = ref(false);
  const session = ref(0);
  let modelValue = '';
  const pastePoints = new Set<PointRef>();
  // 素材库弹窗打开期间保存的插入位置与已选地址，同一时间只有一个弹窗。
  let pending: { kind: MediaKind; editor: IDomEditor; point: PointRef; urls: string[] } | undefined;

  onMounted(() => void loadEditor(props.value ?? ''));

  watch(
    () => props.value ?? '',
    (html) => {
      if (html !== modelValue) void loadEditor(html);
    }
  );

  watch(
    () => props.disabled,
    (disabled) => {
      if (disabled) editor.value?.disable();
      else editor.value?.enable();
    }
  );

  watch(canBrowseMedia, (allowed) => {
    if (!allowed) clearPending();
  });

  onBeforeUnmount(resetEditor);

  function resetEditor() {
    session.value++;
    clearPending();
    pastePoints.forEach((point) => point.unref());
    pastePoints.clear();
    const instance = editor.value;
    editor.value = undefined;
    if (instance) queueMicrotask(() => instance.destroy());
  }

  async function loadEditor(original: string) {
    resetEditor();
    modelValue = original;
    loadFailed.value = false;
    const currentSession = session.value;
    await nextTick();
    if (currentSession !== session.value || !editorHost.value || !toolbarHost.value) return;

    let instance: IDomEditor | undefined;
    try {
      let baseline = '';
      instance = createEditor({
        selector: editorHost.value,
        html: original,
        mode: props.enableTextColor ? 'default' : 'simple',
        config: {
          autoFocus: false,
          readOnly: props.disabled,
          placeholder: '请输入正文',
          customPaste: (current, event) => {
            const data = event.clipboardData;
            if (!data) return true;
            const files = getImageFiles(data);
            if (!files.length) return true;
            event.preventDefault();

            // Excel 复制单元格时，剪贴板可能同时包含 HTML 表格和图片预览。
            const fragment = document.createElement('template');
            fragment.innerHTML = data.getData('text/html');
            if (fragment.content.querySelector('table')) {
              fragment.content.querySelectorAll('img').forEach((image) => image.remove());
              const tableData = new DataTransfer();
              tableData.setData('text/html', fragment.innerHTML);
              tableData.setData('text/plain', data.getData('text/plain'));
              current.insertData(tableData);
            } else {
              void uploadAndInsertImages(current, files, '粘贴图片');
            }
            return false;
          },
          onChange: (current) => {
            if (current !== editor.value || props.disabled) return;
            const html = current.getHtml();
            const value = html === baseline ? original : current.isEmpty() ? '' : html;
            if (value === modelValue) return;
            modelValue = value;
            emit('update:value', value);
          },
          MENU_CONF: {
            [imageMenuKey]: {
              openChooser: () => openChooser('image'),
              canBrowse: () => canBrowseMedia.value,
            },
            [videoMenuKey]: {
              openChooser: () => openChooser('video'),
              canBrowse: (current: IDomEditor) => canBrowseMedia.value && canInsertVideo(current),
            },
            uploadImage: {
              customUpload: (file: File) =>
                uploadAndInsertImages(instance as IDomEditor, [file], '上传图片'),
            },
            insertImage: {
              checkImage: (src: string, _alt: string, href: string) =>
                (isMediaUrl(src) && (!href || isMediaUrl(href))) || '请输入有效的图片地址和链接',
            },
            uploadVideo: {
              customUpload: async (
                file: File,
                insertVideo: (src: string, poster: string) => void
              ) => {
                const current = instance as IDomEditor;
                if (!canUpload(current)) return;
                try {
                  const src = await uploadMediaFile(file, 'video');
                  if (canUpload(current)) insertVideo(src, '');
                } catch (error) {
                  if (current === editor.value) message.error(failureMessage('上传视频', error));
                }
              },
            },
          },
        },
      });
      baseline = instance.getHtml();
      editor.value = instance;
      const moreStyles = nativeGroup('group-more-style');
      createToolbar({
        editor: instance,
        selector: toolbarHost.value,
        config: {
          toolbarKeys: [
            'headerSelect',
            'bold',
            'underline',
            'italic',
            ...(moreStyles ? [moreStyles] : ['through', 'code', 'sup', 'sub', 'clearStyle']),
            ...(props.enableTextColor ? ['color', 'bgColor'] : []),
            //'|',
            //'fontSize',
            //'fontFamily',
            //'lineHeight',
            '|',
            'bulletedList',
            'numberedList',
            'blockquote',
            'codeBlock',
            '|',
            'insertLink',
            toolbarGroup(
              'group-image',
              '图片',
              [imageMenuKey, 'uploadImage', 'insertImage'],
              imageIcon
            ),
            toolbarGroup('group-video', '视频', [videoMenuKey, 'uploadVideo', 'insertVideo']),
            'insertTable',
            '|',
            'undo',
            'redo',
          ],
        },
      });
    } catch {
      editor.value = undefined;
      if (instance) queueMicrotask(() => instance?.destroy());
      loadFailed.value = true;
    }
  }

  function canUpload(instance: IDomEditor) {
    return instance === editor.value && !props.disabled && canUploadMedia.value;
  }

  function failureMessage(action: string, error: unknown) {
    return `${action}失败：${error instanceof Error ? error.message : '请重试'}`;
  }

  // 与原生视频菜单的可用条件一致：光标折叠，且不在代码块、列表项或空节点内。
  function canInsertVideo(instance: IDomEditor) {
    const { selection } = instance;
    return (
      !instance.isDisabled() &&
      selection !== null &&
      SlateRange.isCollapsed(selection) &&
      !DomEditor.getSelectedElems(instance).some((node) => {
        const type = DomEditor.getNodeType(node);
        return type === 'pre' || type === 'list-item' || instance.isVoid(node);
      })
    );
  }

  function clearPending() {
    pending?.point.unref();
    pending = undefined;
  }

  function openChooser(kind: MediaKind) {
    const instance = editor.value;
    const chooser = choosers[kind].value;
    if (!instance || !chooser || props.disabled || !canBrowseMedia.value) return;
    if (kind === 'image' && !instance.selection) instance.focus(true);
    if (!instance.selection || (kind === 'video' && !canInsertVideo(instance))) return;
    clearPending();
    pending = {
      kind,
      editor: instance,
      point: SlateEditor.pointRef(instance, SlateRange.end(instance.selection), {
        affinity: 'backward',
      }),
      urls: [],
    };
    chooser.open();
  }

  function queuePending(kind: MediaKind, value: string | string[] | null) {
    if (pending?.kind !== kind) return;
    const urls = (Array.isArray(value) ? value : value ? [value.trim()] : []).filter(isMediaUrl);
    // 原生视频 HTML 直接拼接 src 属性，拒绝会改变属性内容的字符和实体。
    if (kind === 'video' && urls.some((url) => /["<>]|&(?:#|[a-z][a-z\d]*;)/i.test(url))) {
      message.warning('素材库中的视频地址无效');
      return;
    }
    pending.urls = urls;
  }

  function insertPending(kind: MediaKind) {
    const current = pending;
    if (current?.kind !== kind) return;
    const at = current.point.current;
    clearPending();
    const { editor: instance, urls } = current;
    if (!urls.length || instance !== editor.value || props.disabled || !canBrowseMedia.value) {
      return;
    }
    if (!at) {
      message.warning(`原插入位置已不存在，请重新选择${mediaNames[kind]}`);
      return;
    }
    instance.focus();
    instance.select(at);
    if (kind === 'video' && !canInsertVideo(instance)) return;
    SlateTransforms.insertNodes(instance, mediaNodes(kind, urls), { select: true });
  }

  function mediaNodes(kind: MediaKind, urls: string[]) {
    return urls.map((src) =>
      kind === 'image'
        ? { type: 'image', src, alt: '', href: '', style: {}, children: [{ text: '' }] }
        : { type: 'video', src, poster: '', children: [{ text: '' }] }
    );
  }

  function getImageFiles(data: DataTransfer) {
    const files = Array.from(data.files);
    const candidates = files.length ? files : Array.from(data.items, (item) => item.getAsFile());
    return candidates.filter((file): file is File => !!file?.type.startsWith('image/'));
  }

  async function uploadImageFile(file: File) {
    const extension = imageExtensions[file.type];
    if (extension && !/\.[^.]+$/.test(file.name)) {
      file = new File([file], `${file.name || 'clipboard'}.${extension}`, { type: file.type });
    }
    return uploadMediaFile(file, 'image');
  }

  async function uploadMediaFile(file: File, uploadType: MediaKind) {
    const url = new URL(`${uploadUrl || ''}${urlPrefix || ''}/upload/file`, document.baseURI);
    const attachment = (await http.uploadFile(
      { url: url.href, headers: { 'Content-Type': 'multipart/form-data', uploadType } },
      { file },
      { isShowErrorMessage: false }
    )) as { fileUrl?: string } | undefined;
    if (typeof attachment?.fileUrl !== 'string' || !isMediaUrl(attachment.fileUrl)) {
      throw new Error(`上传接口未返回有效的${mediaNames[uploadType]}地址`);
    }
    return attachment.fileUrl;
  }

  async function uploadAndInsertImages(instance: IDomEditor, files: File[], action: string) {
    if (instance !== editor.value || props.disabled || !instance.selection) return;
    if (!canUploadMedia.value) {
      message.warning(`没有上传权限，无法${action}`);
      return;
    }

    const point = SlateEditor.pointRef(instance, SlateRange.end(instance.selection), {
      affinity: 'backward',
    });
    pastePoints.add(point);
    try {
      const results = await Promise.allSettled(files.map(uploadImageFile));
      if (!canUpload(instance)) return;
      const at = point.current;
      if (!at) {
        message.warning(`原插入位置已不存在，请重新${action}`);
        return;
      }

      const urls = results.flatMap((result) =>
        result.status === 'fulfilled' ? [result.value] : []
      );
      if (urls.length) {
        SlateTransforms.insertNodes(instance, mediaNodes('image', urls), { at, select: false });
      }
      const failure = results.find((result) => result.status === 'rejected');
      if (failure) throw failure.reason;
    } catch (error) {
      if (canUpload(instance)) message.error(failureMessage(action, error));
    } finally {
      if (pastePoints.delete(point)) point.unref();
    }
  }

  function blockImageDrop(event: DragEvent) {
    if (!event.dataTransfer || !getImageFiles(event.dataTransfer).length) return;
    event.preventDefault();
    event.stopPropagation();
    message.info('请通过素材库插入图片');
  }
</script>

<style lang="less" scoped>
  .rich-editor {
    display: flex;
    flex-direction: column;
    width: 100%;
    min-width: 0;
    border: 1px solid var(--w-e-toolbar-border-color);
    border-radius: 6px;
  }
  // 暗色主题按 wangEditor 官方 CSS 变量覆盖，颜色取自 Naive UI 当前主题。
  .rich-editor-dark {
    --w-e-textarea-bg-color: v-bind('themeVars.cardColor');
    --w-e-textarea-color: v-bind('themeVars.textColor2');
    --w-e-textarea-border-color: v-bind('themeVars.borderColor');
    --w-e-textarea-slight-border-color: v-bind('themeVars.dividerColor');
    --w-e-textarea-slight-color: v-bind('themeVars.placeholderColor');
    --w-e-textarea-slight-bg-color: v-bind('themeVars.actionColor');
    --w-e-textarea-selected-border-color: v-bind('themeVars.primaryColor');
    --w-e-textarea-handler-bg-color: v-bind('themeVars.primaryColor');
    --w-e-toolbar-color: v-bind('themeVars.textColor2');
    --w-e-toolbar-bg-color: v-bind('themeVars.cardColor');
    --w-e-toolbar-active-color: v-bind('themeVars.textColor1');
    --w-e-toolbar-active-bg-color: v-bind('themeVars.hoverColor');
    --w-e-toolbar-disabled-color: v-bind('themeVars.textColorDisabled');
    --w-e-toolbar-border-color: v-bind('themeVars.dividerColor');
    --w-e-modal-button-bg-color: v-bind('themeVars.actionColor');
    --w-e-modal-button-border-color: v-bind('themeVars.borderColor');
  }
  // 代码块默认的白色文字阴影在暗色背景上发虚。
  .rich-editor-dark :deep(.w-e-text-container [data-slate-editor] pre > code) {
    text-shadow: none;
  }
  // 全局滚动条是浅色，暗色下改用 Naive UI 滚动条颜色。
  .rich-editor-dark :deep(*::-webkit-scrollbar-track-piece) {
    background-color: transparent;
  }
  .rich-editor-dark :deep(*::-webkit-scrollbar-thumb) {
    background-color: v-bind('themeVars.scrollbarColor');
  }
  .rich-editor-dark :deep(*::-webkit-scrollbar-thumb:hover) {
    background-color: v-bind('themeVars.scrollbarColorHover');
  }
  .rich-editor-toolbar {
    border-bottom: 1px solid var(--w-e-toolbar-border-color);
    border-radius: 6px 6px 0 0;
    background: var(--w-e-toolbar-bg-color);
  }
  .rich-editor-toolbar :deep(.w-e-toolbar > .w-e-bar-item) {
    padding-inline: 2px;
  }
  .rich-editor-toolbar :deep(.w-e-toolbar > .w-e-bar-item > button) {
    padding-inline: 6px;
  }
  .rich-editor-toolbar :deep(.w-e-toolbar > .w-e-bar-divider) {
    margin-inline: 3px;
  }
  .rich-editor-hide-library :deep(.w-e-bar-item:has(> [data-menu-key='hotgoInsertImage'])),
  .rich-editor-hide-library :deep(.w-e-bar-item:has(> [data-menu-key='hotgoInsertVideo'])),
  .rich-editor-hide-upload :deep(.w-e-bar-item:has(> [data-menu-key='uploadImage'])),
  .rich-editor-hide-upload :deep(.w-e-bar-item:has(> [data-menu-key='uploadVideo'])) {
    display: none;
  }
  .rich-editor-content {
    flex: 1;
    min-height: var(--rich-editor-min-height, 300px);
  }
</style>
