<template>
  <div>
    <n-spin :show="show" description="正在生成配置信息...">
      <n-card class="proCard">
        <n-alert v-if="buildMessage" type="warning" class="build-message">
          {{ buildMessage }}
          <n-button v-if="loadFailed" class="ml-2" size="small" :loading="show" @click="initialize">
            重新加载
          </n-button>
        </n-alert>
        <n-alert v-if="loaded && !metadataReady" type="warning" class="build-message">
          {{ metadataError || '正在加载关联表字段，加载完成前不能预览、生成或保存。' }}
          <n-button class="ml-2" size="small" :loading="show" @click="reloadMetadata">
            重试字段加载
          </n-button>
        </n-alert>
        <n-tabs
          v-if="loaded"
          type="card"
          class="card-tabs"
          :value="value"
          animated
          tab-style="min-width: 80px;"
          style="margin: 0 -4px"
          pane-style="padding-left: 4px; padding-right: 4px; box-sizing: border-box;"
          :on-update:value="updateTabs"
          ref="tabsRef"
          @close="handleClose"
          @add="handleAdd"
        >
          <n-tab-pane v-for="panel in panels" :key="panel" :name="panel">
            <template v-if="panel === '基本信息'">
              <BaseInfo
                ref="baseInfoRef"
                v-model:value="genInfo"
                :selectList="selectList"
                @metadata-ready="handleMetadataReady"
              />
            </template>

            <template v-if="panel === '主表字段'">
              <EditMasterCell v-model:value="genInfo" :selectList="selectList" />
            </template>
          </n-tab-pane>

          <n-tab-pane
            v-for="panel in slavePanels"
            :key="panel"
            :name="panel"
            v-show="slavePanels.length > 0"
          >
            <EditSlaveCell
              v-model:value="genInfo"
              :uuid="slaveMap[panel]"
              :selectList="selectList"
            />
          </n-tab-pane>

          <template #suffix>
            <n-space>
              <n-button type="default" :disabled="formBtnLoading" @click="handleBack"
                >返回列表</n-button
              >
              <n-button
                type="primary"
                :disabled="formBtnLoading || !metadataReady"
                :loading="formBtnPreviewLoading"
                @click="preview"
                >预览代码</n-button
              >
              <n-button
                type="success"
                :loading="formBtnLoading"
                :disabled="!metadataReady"
                @click="submitBuild"
                >提交生成</n-button
              >
              <n-button
                type="info"
                dashed
                :disabled="formBtnLoading || !metadataReady"
                @click="submitSave"
                >仅保存配置</n-button
              >
            </n-space>
          </template>
        </n-tabs>

        <n-modal
          v-model:show="showModal"
          :block-scroll="false"
          :mask-closable="false"
          :show-icon="false"
          preset="card"
          title="预览代码"
          style="width: 95%"
        >
          <n-alert v-if="previewFormRevision !== formRevision" type="warning" class="mb-2">
            配置已变更，请关闭预览并重新预览后再生成。
          </n-alert>
          <PreviewTab :previewModel="previewModel" />
          <template #action>
            <n-space justify="end">
              <n-button @click="() => (showModal = false)">关闭</n-button>
              <n-button type="info" :loading="formBtnLoading" @click="submitBuild"
                >提交生成</n-button
              >
            </n-space>
          </template>
        </n-modal>
      </n-card>
    </n-spin>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, ref, watch } from 'vue';
  import type { ComponentPublicInstance } from 'vue';
  import { useRouter } from 'vue-router';
  import { useDialog, useMessage, useNotification } from 'naive-ui';
  import BaseInfo from './components/BaseInfo.vue';
  import EditMasterCell from './components/EditMasterCell.vue';
  import EditSlaveCell from './components/EditSlaveCell.vue';
  import { Selects, View, Preview, Build, EditRaw } from '@/api/develop/code';
  import { selectListObj, newState, formatColumns } from '@/views/develop/code/components/model';
  import PreviewTab from '@/views/develop/code/components/PreviewTab.vue';
  import { isJsonString } from '@/utils/is';
  import { ResultEnum } from '@/enums/httpEnum';

  interface Props {
    genId?: number;
  }
  const props = withDefaults(defineProps<Props>(), { genId: 0 });
  const router = useRouter();
  const routeGenId = computed(() => Number(router.currentRoute.value.params.id ?? props.genId));
  const show = ref(false);
  const loaded = ref(false);
  const loadFailed = ref(false);
  const message = useMessage();
  const selectList = ref<any>(selectListObj);
  const genInfo = ref(newState(null));
  const baseInfoRef = ref<ComponentPublicInstance & { reloadOptions?: () => void }>();
  const metadataReady = ref(false);
  const metadataError = ref('');
  const tabsRef = ref();
  const value = ref('基本信息');
  const panels = ref(['基本信息', '主表字段']);
  const slaveMap = ref<Record<string, string>>({});
  const slavePanels = ref<any>([]);
  const showModal = ref(false);
  const formBtnLoading = ref(false);
  const formBtnPreviewLoading = ref(false);
  const previewModel = ref<any>();
  const previewFormRevision = ref(-1);
  const dialog = useDialog();
  const notification = useNotification();
  const buildMessage = ref('');
  let disposed = false;
  let checkingBuild = false;
  let requestVersion = 0;
  let previewVersion = 0;
  let formRevision = 0;
  let metadataRevision = 0;
  onBeforeUnmount(() => {
    disposed = true;
    requestVersion++;
  });

  function isCurrent(id: number, version: number) {
    return !disposed && id === routeGenId.value && version === requestVersion;
  }

  function invalidateForm() {
    formRevision++;
    previewVersion++;
  }

  function handleMetadataReady(ready: boolean, error = '') {
    metadataReady.value = ready;
    metadataError.value = error;
    metadataRevision++;
  }

  function handleFormChange() {
    formRevision++;
    previewVersion++;
    formBtnPreviewLoading.value = false;
  }

  function ensureMetadataReady() {
    if (metadataReady.value) return true;
    message.warning(metadataError.value || '正在加载关联表字段，请稍后再试；加载失败时请先重试。');
    return false;
  }

  function reloadMetadata() {
    metadataReady.value = false;
    metadataError.value = '';
    baseInfoRef.value?.reloadOptions?.();
  }

  function currentFormSnapshot() {
    return { form: newState(genInfo.value), revision: formRevision };
  }

  watch(routeGenId, initialize, { immediate: true });

  async function initialize() {
    const version = ++requestVersion;
    ++previewVersion;
    const id = routeGenId.value;
    loaded.value = false;
    metadataReady.value = false;
    metadataError.value = '';
    invalidateForm();
    showModal.value = false;
    formBtnLoading.value = false;
    formBtnPreviewLoading.value = false;
    checkingBuild = false;
    loadFailed.value = false;
    buildMessage.value = '';
    show.value = Number.isSafeInteger(id) && id > 0;
    if (!show.value) {
      buildMessage.value = '生成ID不正确，请返回列表重新打开配置。';
      return;
    }
    try {
      for (let attempt = 0; attempt < 10 && isCurrent(id, version); attempt++) {
        try {
          const options = await Selects({}, { isShowErrorMessage: false });
          if (!isCurrent(id, version)) return;
          selectList.value = options;
          await getGenInfo(id, version);
          if (!isCurrent(id, version)) return;
          loaded.value = true;
          return;
        } catch (error: any) {
          if (!isCurrent(id, version)) return;
          if (attempt === 9) {
            loadFailed.value = true;
            buildMessage.value = `生成配置加载失败：${error?.message || '服务暂时不可用'}。请稍后重新加载，无需再次提交生成。`;
          } else {
            buildMessage.value = '正在等待后端恢复并重新加载生成配置...';
            await new Promise((resolve) => window.setTimeout(resolve, 1500));
          }
        }
      }
    } finally {
      if (isCurrent(id, version)) show.value = false;
    }
  }

  async function getGenInfo(id: number, version: number) {
    const result = await View({ id }, { isShowErrorMessage: false });
    if (!isCurrent(id, version)) return;
    applyGenInfo(result);
    if (result.building) {
      formBtnLoading.value = true;
      void waitForBuildResult(true, '', false, id, version);
    }
  }

  function applyGenInfo(tmp) {
    // 导入主表数据
    tmp.masterColumns = formatColumns(tmp.masterColumns);

    // 导入生成选项
    if (isJsonString(tmp.options)) {
      tmp.options = JSON.parse(tmp.options);
    }
    tmp.options ||= {};

    // 预设流程
    if (!tmp.options.presetStep) {
      tmp.options.presetStep = {
        formGridCols: 1,
      };
    }

    // 树表
    if (!tmp.options.tree) {
      tmp.options.tree = {
        titleColumn: null,
        styleType: 1,
      };
    }

    genInfo.value = tmp;
    formRevision++;
    buildMessage.value = tmp.buildMessage || '';
  }

  function syncBuildInfo(result) {
    // 状态核对不替换可编辑配置，避免重建字段表、关联表和基本信息选项。
    Object.assign(genInfo.value, {
      status: result.status,
      updatedAt: result.updatedAt,
      building: result.building,
      buildSucceeded: result.buildSucceeded,
      buildFiles: result.buildFiles,
      buildStatusLabel: result.buildStatusLabel,
      buildMessage: result.buildMessage || '',
    });
    buildMessage.value = result.buildMessage || '';
  }

  const formStructure = computed(() =>
    JSON.stringify({
      genType: genInfo.value.genType,
      dbName: genInfo.value.dbName,
      tableName: genInfo.value.tableName,
      join: (Array.isArray(genInfo.value.options?.join) ? genInfo.value.options.join : []).map(
        (item) => ({ uuid: item?.uuid, linkTable: item?.linkTable, alias: item?.alias })
      ),
    })
  );

  watch(formStructure, (_, previous) => {
    if (previous === undefined) return;
    invalidateForm();
    const genType = genInfo.value.genType;
    const join = genInfo.value.options?.join;
    if (genType >= 10 && genType < 20) {
      handleAdd('主表字段');
    } else {
      handleClose('主表字段');
    }

    const previousValue = value.value;
    slavePanels.value = [];
    slaveMap.value = {};
    for (const item of Array.isArray(join) ? join : []) {
      if (item?.uuid && item.alias) {
        handleSlaveAdd('关联表[ ' + item.alias + ' ]', item);
      }
    }
    if (![...panels.value, ...slavePanels.value].includes(previousValue)) {
      value.value = panels.value[0] || '基本信息';
    }
    metadataReady.value = false;
  });
  watch(genInfo, handleFormChange, { deep: true });

  function updateTabs(tabValue: string | number) {
    value.value = String(tabValue);
  }

  function handleAdd(name: string) {
    const nameIndex = panels.value.findIndex((panelName) => panelName === name);
    if (!~nameIndex) {
      panels.value.push(name);
    }
  }

  function handleSlaveAdd(name: string, join) {
    const nameIndex = slavePanels.value.findIndex((panelName) => panelName === name);
    if (!~nameIndex) {
      slavePanels.value.push(name);
      slaveMap.value[name] = join.uuid;
    }
  }

  function handleClose(name: string) {
    const nameIndex = panels.value.findIndex((panelName) => panelName === name);
    if (!~nameIndex) return;
    panels.value.splice(nameIndex, 1);
    if (name === value.value) {
      value.value = panels.value[Math.min(nameIndex, panels.value.length - 1)] || '基本信息';
    }
  }

  function metadataIsCurrent(revision: number) {
    return revision === metadataRevision && metadataReady.value;
  }

  async function preview() {
    if (
      formBtnPreviewLoading.value ||
      formBtnLoading.value ||
      !loaded.value ||
      !ensureMetadataReady()
    )
      return;
    const id = routeGenId.value;
    const version = requestVersion;
    const { form, revision } = currentFormSnapshot();
    const previewMetadataRevision = metadataRevision;
    const previewRequest = ++previewVersion;
    const isCurrentPreview = () =>
      isCurrent(id, version) &&
      previewRequest === previewVersion &&
      revision === formRevision &&
      metadataIsCurrent(previewMetadataRevision);
    formBtnPreviewLoading.value = true;
    try {
      const res = await Preview(form, { isShowErrorMessage: false });
      if (!isCurrentPreview()) return;
      previewModel.value = res;
      previewFormRevision.value = formRevision;
      showModal.value = true;
    } catch (error: any) {
      if (isCurrentPreview()) {
        message.error(`预览代码失败：${error?.message || '服务暂时不可用'}`);
      }
    } finally {
      if (previewRequest === previewVersion) formBtnPreviewLoading.value = false;
    }
  }

  function submitBuild() {
    if (formBtnLoading.value || !loaded.value || !ensureMetadataReady()) return;
    if (previewFormRevision.value !== formRevision || !previewModel.value) {
      message.warning('配置已变更，请重新预览后再生成。');
      return;
    }
    const id = routeGenId.value;
    const version = requestVersion;
    const files = Object.entries(previewModel.value.views ?? {}).map(([name, raw]) => ({
      name,
      ...(raw as any),
    }));
    const overwrites = files
      .filter((file) => file.meth === 2)
      .map((file) => file.path || file.name);
    const skipped = files.filter((file) => file.meth === 3).length;
    const menuSql = files.find((file) => file.name === 'source.sql');
    const menuNote =
      menuSql?.meth === 3 ? '已有菜单 SQL 将跳过；新菜单路由冲突已在预览时检查。' : '';
    const overwriteList = overwrites.slice(0, 6).join('、');
    const omitted = overwrites.length > 6 ? `等 ${overwrites.length} 个文件` : '';
    const summary = overwrites.length
      ? `将覆盖 ${overwriteList}${omitted}${skipped ? `；另有 ${skipped} 个文件会跳过` : ''}。${menuNote}确认继续吗？`
      : `本次不会覆盖已有文件${skipped ? `，有 ${skipped} 个文件会跳过` : ''}。${menuNote}确认提交生成吗？`;
    dialog.info({
      title: '确认生成',
      content: summary,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        // Naive UI 会等待返回的 Promise；同步返回，让确认框立即关闭。
        void runBuild(id, version);
      },
    });
  }

  async function runBuild(id: number, version: number) {
    if (formBtnLoading.value || !isCurrent(id, version) || !ensureMetadataReady()) return;
    const { form, revision } = currentFormSnapshot();
    const buildRevision = metadataRevision;
    formBtnLoading.value = true;
    ++previewVersion;
    formBtnPreviewLoading.value = false;
    showModal.value = false;
    buildMessage.value = '正在生成代码，请等待完成。使用热编译时服务可能重新加载，请勿重复提交。';
    try {
      const result = await Build(form);
      if (!isCurrent(id, version) || revision !== formRevision || !metadataIsCurrent(buildRevision))
        return;
      if (!result || typeof result.code !== 'number') {
        throw new Error('生成响应无效，正在核对后台结果');
      }
      if (result.code !== ResultEnum.SUCCESS) {
        // 后台明确返回失败时保留本次错误，不能用上次成功的记录覆盖。
        const detail = result.message || '生成未完成，请查看后台日志';
        message.error(detail);
        try {
          const info = await View({ id }, { isShowErrorMessage: false });
          if (isCurrent(id, version)) syncBuildInfo(info);
        } catch {
          // 服务重启时暂时无法刷新详情，仍保留后台已返回的本次生成错误。
        }
        if (isCurrent(id, version)) buildMessage.value = detail;
        return;
      }
      // 详情核对后再提示完成，避免成功响应与后台状态矛盾时误导用户。
      await waitForBuildResult(false, '', true, id, version);
    } catch (error: any) {
      // 网络中断不能证明生成失败；服务恢复后查询后台真实状态。
      const detail = error?.message || '生成请求未确认完成';
      if (!isCurrent(id, version)) return;
      buildMessage.value = detail;
      await waitForBuildResult(false, detail, false, id, version);
    } finally {
      if (isCurrent(id, version) && !checkingBuild) {
        formBtnLoading.value = false;
      }
    }
  }

  function submitSave() {
    if (formBtnLoading.value || !loaded.value || !ensureMetadataReady()) return;
    const id = routeGenId.value;
    const version = requestVersion;
    dialog.info({
      title: '提示',
      content: '你确定要保存生成配置吗？',
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => void save(id, version),
    });
  }

  function isBusinessRejection(error: any) {
    return typeof error?.code === 'number' && error.code !== ResultEnum.TIMEOUT;
  }

  async function save(id: number, version: number) {
    if (formBtnLoading.value || !isCurrent(id, version) || !ensureMetadataReady()) return;
    const { form, revision } = currentFormSnapshot();
    const saveMetadataRevision = metadataRevision;
    formBtnLoading.value = true;
    ++previewVersion;
    formBtnPreviewLoading.value = false;
    try {
      const result = await EditRaw(form);
      if (!result || typeof result.code !== 'number') {
        throw new Error('保存响应无效，正在核对后台结果');
      }
      if (result.code !== ResultEnum.SUCCESS) {
        const rejection = new Error(result.message || '后台拒绝了本次配置');
        Object.assign(rejection, { code: result.code });
        throw rejection;
      }
      if (
        !isCurrent(id, version) ||
        revision !== formRevision ||
        !metadataIsCurrent(saveMetadataRevision)
      )
        return;
      try {
        await getGenInfo(id, version);
        if (isCurrent(id, version)) message.success('生成配置已保存');
      } catch {
        if (isCurrent(id, version)) {
          buildMessage.value =
            '配置已保存，但详情刷新失败，请稍后刷新页面核对最新配置；不要重复保存。';
          message.warning(buildMessage.value);
        }
      }
    } catch (error: any) {
      if (!isCurrent(id, version)) return;
      if (isBusinessRejection(error)) {
        message.error(`保存生成配置失败：${error?.message || '后台拒绝了本次配置'}`);
      } else {
        buildMessage.value =
          '保存请求结果未知：连接可能在后台写入后中断，请稍后刷新详情核对，不要重复保存。';
        message.warning(buildMessage.value);
      }
    } finally {
      if (isCurrent(id, version) && !checkingBuild) formBtnLoading.value = false;
    }
  }

  async function waitForBuildResult(
    observedRunning: boolean,
    requestError: string,
    confirmedSuccess: boolean,
    id: number,
    version: number
  ) {
    if (checkingBuild || !isCurrent(id, version)) return;
    checkingBuild = true;
    formBtnLoading.value = true;
    // 生成请求已明确成功时只做短时详情同步；未确认的任务仍按生成超时核对。
    const deadline = Date.now() + (confirmedSuccess ? 30 * 1000 : 10 * 60 * 1000);
    let observedResult = false;
    if (confirmedSuccess) {
      buildMessage.value = '代码已生成，正在等待后端重新加载并同步文件状态，请勿重复提交。';
    }
    try {
      while (Date.now() < deadline && isCurrent(id, version)) {
        await new Promise((resolve) => window.setTimeout(resolve, 1500));
        if (!isCurrent(id, version)) return;
        try {
          const result = await View({ id }, { isShowErrorMessage: false });
          if (!isCurrent(id, version)) return;
          observedResult = true;
          syncBuildInfo(result);
          if (result.building) {
            observedRunning = true;
            buildMessage.value =
              result.buildMessage || '后台仍有生成任务正在执行，请等待结果核对。';
            continue;
          }
          const statusOption = selectList.value.status.find((item) => item.value === result.status);
          if (result.buildSucceeded) {
            if (confirmedSuccess) {
              buildSuccessNotify();
            } else if (observedRunning) {
              message.success(statusOption?.label || '生成已完成，请返回列表查看结果');
            } else {
              // 没有观察到本次任务执行，后台的旧成功状态不能证明本次请求成功。
              buildMessage.value = [
                requestError,
                `后台记录为${statusOption?.label || '已完成'}，本次请求结果未确认，请核对文件。`,
              ]
                .filter(Boolean)
                .join('；');
              message.warning(buildMessage.value);
            }
          } else {
            buildMessage.value = confirmedSuccess
              ? `生成接口已返回成功，但后台记录尚未确认，请核对文件和后台日志${result.buildMessage ? `：${result.buildMessage}` : '。'}`
              : [requestError, result.buildMessage].filter(Boolean).join('；') ||
                '暂时无法确认生成结果，请返回列表核对。';
            message.warning(buildMessage.value);
          }
          return;
        } catch {
          if (!isCurrent(id, version)) return;
          buildMessage.value = confirmedSuccess
            ? '代码已生成，后端暂时无法连接，正在等待服务恢复并同步文件状态...'
            : '后端暂时无法连接，正在等待服务恢复并核对生成结果...';
        }
      }
      if (isCurrent(id, version)) {
        if (confirmedSuccess && !observedResult) {
          buildMessage.value =
            '代码已生成，但暂时无法同步详情，请待后端恢复后刷新列表，无需重复提交生成。';
          buildSuccessNotify();
        } else {
          buildMessage.value = confirmedSuccess
            ? '生成接口已返回成功，但后台仍有生成任务未确认结束，请稍后刷新列表核对，勿重复提交。'
            : '暂时无法确认生成结果，请待后端恢复后刷新列表核对。已有文件不会因此被删除。';
        }
      }
    } finally {
      if (isCurrent(id, version)) {
        checkingBuild = false;
        formBtnLoading.value = false;
      }
    }
  }

  function buildSuccessNotify() {
    notification.success({
      title: '代码生成完成',
      content:
        '后台已完成生成。请待服务重新加载完成后刷新一次，以加载新菜单；未使用热编译时请先重启服务。',
      duration: 8000,
    });
  }

  function handleBack() {
    dialog.info({
      title: '提示',
      content: '你确定要返回生成列表？系统不会主动保存更改',
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        router.push({ name: 'develop_code' });
      },
    });
  }
</script>
<style lang="less" scoped>
  .build-message {
    margin-bottom: 16px;
  }
  .card-tabs .n-tabs-nav--bar-type {
    padding-left: 4px;
  }
  ::v-deep(.alert-margin) {
    margin-bottom: 20px;
  }
  ::v-deep(.tag-margin) {
    margin-bottom: 10px;
  }

  ::v-deep(.code-scrollbar) {
    height: calc(100vh - 300px);
    background: #282b2e;
    color: #e0e2e4;
    padding: 10px;
  }
</style>
