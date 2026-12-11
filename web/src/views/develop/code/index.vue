<template>
  <div>
    <n-card :bordered="false" class="proCard" title="代码生成">
      <BasicForm
        @register="register"
        @submit="handleSubmit"
        @reset="handleReset"
        ref="searchFormRef"
      >
        <template #statusSlot="{ model, field }">
          <n-input v-model:value="model[field]" />
        </template>
      </BasicForm>

      <BasicTable
        :columns="columns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        ref="actionRef"
        :actionColumn="actionColumn"
        :checked-row-keys="checkedIds"
        :on-update-checked-row-keys="onCheckedRow"
        :scroll-x="1090"
        :resizeHeightOffset="-10000"
      >
        <template #tableTitle>
          <n-button type="primary" @click="addTable">
            <template #icon>
              <n-icon>
                <PlusOutlined />
              </n-icon>
            </template>
            立即生成
          </n-button>
          <n-button
            type="error"
            @click="batchDelete"
            :disabled="busy || !canDeleteConfig || !checkedIds.length"
            class="min-left-space"
          >
            <template #icon>
              <n-icon>
                <DeleteOutlined />
              </n-icon>
            </template>
            批量删除配置
          </n-button>
        </template>
      </BasicTable>

      <n-modal
        v-model:show="showModal"
        :mask-closable="false"
        :show-icon="false"
        preset="dialog"
        title="立即生成"
        :style="{
          width: dialogWidth,
        }"
      >
        <!--      <n-alert :show-icon="false" type="info">-->
        <!--        注意：！-->
        <!--      </n-alert>-->
        <n-form
          :model="formParams"
          :rules="rules"
          ref="formRef"
          label-placement="left"
          :label-width="80"
          class="py-4"
        >
          <n-form-item label="生成类型" path="genType">
            <n-select
              placeholder="请选择"
              :options="selectList.genType"
              v-model:value="formParams.genType"
              :on-update:value="onUpdateValueGenType"
            />
          </n-form-item>

          <n-form-item
            label="数据库"
            path="dbName"
            v-if="formParams.genType >= 10 && formParams.genType < 20"
          >
            <n-select
              placeholder="请选择"
              :options="selectList.db"
              v-model:value="formParams.dbName"
              @update:value="handleDbUpdateValue"
            />
          </n-form-item>
          <n-form-item
            label="数据库表"
            path="tableName"
            v-if="formParams.genType >= 10 && formParams.genType < 20"
          >
            <n-select
              filterable
              tag
              :loading="tablesLoading"
              placeholder="请选择"
              :options="selectList.tables"
              v-model:value="formParams.tableName"
              @update:value="handleTableUpdateValue"
              :disabled="formParams.dbName === ''"
            />
          </n-form-item>

          <n-form-item label="生成模板" path="genTemplate">
            <n-select
              placeholder="请选择"
              :options="genTemplateOptions"
              v-model:value="formParams.genTemplate"
              :onFocus="onFocusGenTemplate"
              @update:value="handleGenTemplateUpdateValue"
            />
          </n-form-item>

          <n-form-item label="选择插件" path="addonName" v-show="selectAddon">
            <n-select
              placeholder="请选择"
              :options="selectList.addons"
              v-model:value="formParams.addonName"
            />
          </n-form-item>

          <n-form-item
            label="菜单名称"
            path="tableComment"
            v-show="formParams.genType >= 10 && formParams.genType < 20"
          >
            <n-input placeholder="请输入" v-model:value="formParams.tableComment" />
          </n-form-item>

          <n-form-item label="实体命名" path="varName">
            <n-input placeholder="请输入" v-model:value="formParams.varName" />
          </n-form-item>
        </n-form>

        <template #action>
          <n-space>
            <n-button @click="() => (showModal = false)">取消</n-button>
            <n-button type="info" :loading="formBtnLoading" @click="confirmForm">生成配置</n-button>
          </n-space>
        </template>
      </n-modal>
    </n-card>
  </div>
</template>

<script lang="ts" setup>
  import { computed, h, onActivated, onBeforeMount, reactive, ref, type VNode } from 'vue';
  import type { ModifiedBuildFile } from '@/api/develop/code';
  import { NButton, NTag, useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, FormSchema, useForm } from '@/components/Form/index';
  import { Delete, DeleteBuild, Edit, List, Selects, TableSelect } from '@/api/develop/code';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useRouter } from 'vue-router';
  import { PlusOutlined, DeleteOutlined } from '@vicons/antd';
  import { newState } from '@/views/develop/code/components/model';

  const selectList = ref({
    db: [],
    genType: [],
    status: [],
    tables: [],
    formMode: [],
    formRole: [],
    dictMode: [],
    whereMode: [],
    addons: [],
  });
  const checkedIds = ref<number[]>([]);
  const pageRows = ref<Recordable[]>([]);
  const busy = ref(false);
  const { hasPermission } = usePermission();
  const canDeleteConfig = computed(() => hasPermission(['/genCodes/delete']));
  const columns = [
    {
      type: 'selection' as const,
      key: 'selection',
      disabled: (row) => busy.value || !canDeleteConfig.value || row.canDeleteConfig !== true,
    },
    {
      title: 'ID',
      key: 'id',
      width: 60,
    },
    {
      title: '模板',
      key: 'genTemplate',
      render(row) {
        return h('p', { id: 'app' }, [
          h('div', {
            innerHTML: '<div><p>' + row.genTemplateGroup + '</p></div>',
          }),
          h('div', {
            innerHTML:
              '<div><p>' + getOptionLabel(selectList.value.genType, row.genType) + '</p></div>',
          }),
        ]);
      },
      width: 120,
    },
    {
      title: '数据库',
      key: 'dbName',
      width: 280,
      render(row) {
        return h('p', { id: 'app' }, [
          h('div', {
            innerHTML: '<div><p>' + row.dbName + '</p></div>',
          }),
          h('div', {
            innerHTML: '<div><p>' + row.tableName + '</p></div>',
          }),
        ]);
      },
    },
    {
      title: '实体命名',
      key: 'varName',
      render(row) {
        return row.varName;
      },
      width: 140,
    },
    {
      title: '生成名称',
      key: 'tableComment',
      width: 140,
    },
    {
      title: '生成状态',
      key: 'status',
      render(row) {
        const label = row.buildStatusLabel || getOptionLabel(selectList.value.status, row.status);
        return h('div', { class: 'build-status' }, [
          h(
            NTag,
            {
              size: 'small',
              type: row.building ? 'info' : row.buildSucceeded ? 'success' : 'warning',
              bordered: false,
            },
            { default: () => label }
          ),
          h(
            NButton,
            {
              text: true,
              size: 'small',
              onClick: () =>
                dialog.info({
                  title: `${row.varName} · ${label}`,
                  content: () =>
                    h('div', [
                      h('p', `已有生成文件 ${row.buildFiles ?? '未知'} 个`),
                      h('p', row.buildMessage),
                      h('p', row.cleanupMessage),
                      renderModifiedFiles(row.modifiedFiles),
                    ]),
                  positiveText: '关闭',
                }),
            },
            { default: () => '详情' }
          ),
        ]);
      },
      width: 150,
    },
    {
      title: '创建时间',
      key: 'createdAt',
      width: 180,
    },
  ];

  const dialog = useDialog();
  const searchFormRef = ref<any>();

  const schemas = ref<FormSchema[]>([
    {
      field: 'genType',
      component: 'NSelect',
      label: '生成类型',
      componentProps: {
        placeholder: '请选择生成类型',
        options: [],
        onUpdateValue: (e: any) => {
          console.log(e);
        },
      },
    },
    {
      field: 'varName',
      component: 'NInput',
      label: '实体命名',
      componentProps: {
        placeholder: '请输入实体命名',
        onInput: (e: any) => {
          console.log(e);
        },
      },
      rules: [{ trigger: ['blur'] }],
    },
    {
      field: 'status',
      component: 'NSelect',
      label: '生成状态',
      componentProps: {
        placeholder: '请选择状态码',
        options: [],
        onUpdateValue: (e: any) => {
          console.log(e);
        },
      },
    },
  ]);

  const router = useRouter();
  const showModal = ref(false);
  const formBtnLoading = ref(false);
  const formRef: any = ref(null);
  const message = useMessage();
  const actionRef = ref();
  const formParams = ref<any>();

  const rules = {
    varName: {
      required: true,
      trigger: ['blur', 'input'],
      message: '实体命名不能为空,首字母大写',
    },
  };

  const actionColumn = reactive({
    width: 280,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '生成配置',
            onClick: handleEdit.bind(null, record),
          },
          {
            label: '删除生成代码',
            type: 'warning',
            disabled:
              busy.value || !hasPermission(['/genCodes/deleteBuild']) || !canRequestCleanup(record),
            onClick: () => handleDeleteBuild(record),
          },
          {
            label: '删除配置',
            type: 'error',
            disabled: busy.value || !canDeleteConfig.value || record.canDeleteConfig !== true,
            onClick: () => confirmDelete([record]),
          },
        ],
      });
    },
  });

  const [register, {}] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas,
  });

  function onCheckedRow(keys: number[]) {
    checkedIds.value = pageRows.value
      .filter((row) => keys.includes(row.id) && row.canDeleteConfig === true)
      .map((row) => row.id);
  }

  function batchDelete() {
    if (busy.value || !canDeleteConfig.value) return;
    const rows = pageRows.value.filter((row) => checkedIds.value.includes(row.id));
    if (rows.length === checkedIds.value.length) confirmDelete(rows);
  }

  function deleteConfigs(ids: number[], configFingerprint?: string) {
    if (!canDeleteConfig.value) throw new Error('缺少删除生成配置的权限');
    return Delete({ id: ids, ...(configFingerprint ? { configFingerprint } : {}) });
  }

  function confirmDelete(rows: Recordable[]) {
    if (
      busy.value ||
      !canDeleteConfig.value ||
      !rows.length ||
      rows.some((row) => row.canDeleteConfig !== true)
    )
      return;
    const ids = rows.map((row) => row.id);
    confirmOperation(
      '删除生成配置',
      `将删除 ${ids.length} 条生成配置。已有文件和菜单会保留。`,
      () => deleteConfigs(ids),
      `已删除 ${ids.length} 条配置`
    );
  }

  function canRequestCleanup(row: Recordable) {
    if (row.modifiedFiles?.length || row.canConfirmCleanBuild === true) {
      return row.canConfirmCleanBuild === true && !!row.modifiedFiles?.length;
    }
    return row.canCleanBuild === true;
  }

  function renderModifiedFiles(files?: ModifiedBuildFile[]) {
    if (!files?.length) return null;
    return h('div', [
      h('p', `已修改的生成文件（${files.length} 个）`),
      h(
        'ul',
        { class: 'max-h-48 overflow-y-auto break-all' },
        files.map(({ path }) => h('li', path))
      ),
    ]);
  }

  function handleDeleteBuild(row: Recordable) {
    if (busy.value || !hasPermission(['/genCodes/deleteBuild']) || !canRequestCleanup(row)) return;
    const deleteConfig = canDeleteConfig.value;
    const title = deleteConfig ? '删除生成代码和配置' : '删除生成代码';
    const id = row.id;
    const files: ModifiedBuildFile[] = (row.modifiedFiles || []).map(({ path, sha256 }) => ({
      path,
      sha256,
    }));
    confirmOperation(
      title,
      () =>
        h('div', [
          h(
            'p',
            deleteConfig
              ? `将删除 ${row.varName} 的生成代码和本次生成的菜单，再删除生成配置。业务表及其数据将保留。`
              : `将删除 ${row.varName} 的生成代码和本次生成的菜单。生成配置、业务表及其数据将保留。`
          ),
          h('p', '本次生成创建并记录的目录会在清空后移除，已有目录和仍含文件的目录会保留。'),
          h('p', row.cleanupMessage),
          renderModifiedFiles(files),
          files.length ? h('p', '以上文件也会被删除，其中的修改将丢失。') : null,
        ]),
      async () => {
        const cleanupResult = await DeleteBuild(
          files.length ? { id, confirmedModifiedFiles: files } : { id }
        );
        if (deleteConfig) {
          if (
            typeof cleanupResult?.configFingerprint !== 'string' ||
            !cleanupResult.configFingerprint.trim()
          ) {
            throw new Error(
              '生成代码和关联菜单已清理，但未取得配置校验标识。请刷新后使用“删除配置”重试。'
            );
          }
          try {
            await deleteConfigs([id], cleanupResult.configFingerprint);
          } catch {
            throw new Error(
              '生成代码和关联菜单已清理，但配置删除失败或配置已变更。请刷新后使用“删除配置”重试。'
            );
          }
        }
      },
      deleteConfig
        ? '已删除生成代码、关联菜单和生成配置'
        : '已清理生成代码和关联菜单，生成配置已保留',
      files.length ? `${title}（含已修改文件）` : title
    );
  }

  function confirmOperation(
    title: string,
    content: string | (() => VNode),
    submit: () => Promise<unknown>,
    success: string,
    positiveText = title
  ) {
    const confirmation = dialog.warning({
      title,
      content,
      positiveText,
      negativeText: '取消',
      onPositiveClick: async () => {
        if (busy.value) return false;
        busy.value = true;
        confirmation.loading = true;
        try {
          await submit();
          message.success(success);
        } catch (error) {
          message.error(error instanceof Error ? error.message : `${title}失败，请刷新后核对结果`);
        } finally {
          try {
            await actionRef.value?.reload();
          } finally {
            busy.value = false;
            confirmation.loading = false;
          }
        }
      },
    });
  }

  const loadDataTable = async (res) => {
    checkedIds.value = [];
    pageRows.value = [];
    mapWidth();
    const result = await List({ ...res, ...searchFormRef.value?.formModel });
    pageRows.value = result.list || [];
    return result;
  };

  function reloadTable() {
    actionRef.value.reload();
  }

  function handleEdit(record: Recordable) {
    router.push({ name: 'develop_code_deploy', params: { id: record.id } });
  }

  function handleSubmit(_values: Recordable) {
    reloadTable();
  }

  function handleReset(_values: Recordable) {
    reloadTable();
  }

  function addTable() {
    showModal.value = true;
    formParams.value = newState(null);
  }

  function confirmForm(e) {
    e.preventDefault();
    formBtnLoading.value = true;
    formRef.value.validate((errors) => {
      if (!errors) {
        Edit(formParams.value).then((res) => {
          message.success('配置已创建，正在前往配置');
          setTimeout(() => {
            showModal.value = false;
            router.push({ name: 'develop_code_deploy', params: { id: res.id } });
          });
        });
      } else {
        message.error('请填写完整信息');
      }
      formBtnLoading.value = false;
    });
  }

  const dialogWidth = ref('50%');
  function mapWidth() {
    let val = document.body.clientWidth;
    const def = 840; // 默认宽度
    if (val < def) {
      dialogWidth.value = '100%';
    } else {
      dialogWidth.value = def + 'px';
    }
    return dialogWidth.value;
  }

  function getOptionLabel(options, value) {
    if (!options || options?.length === 0) {
      return `unknown`;
    }
    for (const item of options) {
      if (item.value == value) {
        return item.label;
      }
    }
    return `unknown`;
  }

  const loadSelect = async () => {
    selectList.value = await Selects({});
    for (const item of schemas.value) {
      switch (item.field) {
        case 'status':
          item.componentProps.options = selectList.value.status;
          break;
        case 'genType':
          item.componentProps.options = selectList.value.genType;
          break;
      }
    }
  };

  const tablesLoading = ref(false);
  // 处理选项更新
  async function handleDbUpdateValue(value: string | number | Array<string | number> | null) {
    tablesLoading.value = true;
    await loadTableSelect(value);
    tablesLoading.value = false;
  }

  async function loadTableSelect(value) {
    selectList.value.tables = await TableSelect({ name: value });
  }

  function handleTableUpdateValue(value, option) {
    formParams.value.varName = option?.defVarName as string;
    formParams.value.daoName = option?.daoName as string;
    formParams.value.tableComment = option?.defTableComment as string;
  }

  const genTemplateOptions = ref([]);
  function onFocusGenTemplate() {
    for (let i = 0; i < selectList.value.genType?.length; i++) {
      if (selectList.value.genType[i].value === formParams.value.genType) {
        genTemplateOptions.value = selectList.value.genType[i].templates;
        formParams.value.genTemplate = null;
      }
    }
  }

  function onUpdateValueGenType(value) {
    formParams.value.genType = value;
    onFocusGenTemplate();
  }

  const selectAddon = ref(false);
  function handleGenTemplateUpdateValue(value, option) {
    formParams.value.genTemplate = value;
    selectAddon.value = option.isAddon === true;
  }

  onBeforeMount(async () => {
    await loadSelect();
  });

  // 从生成配置返回时刷新缓存列表，避免继续显示生成前的状态。
  onActivated(() => {
    actionRef.value?.reload();
  });
</script>

<style lang="less" scoped>
  :deep(.build-status) {
    display: flex;
    align-items: center;
    gap: 6px;
  }
</style>
