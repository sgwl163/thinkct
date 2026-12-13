<template>
  <div>
    <n-alert v-if="loadError" type="warning" class="mb-2">
      {{ loadError }}
      <n-button class="ml-2" size="small" @click="reloadOptions">重新加载</n-button>
    </n-alert>
    <div>
      <n-card
        :bordered="true"
        title="基本设置"
        class="proCard mt-2"
        size="small"
        :segmented="{ content: true }"
      >
        <n-form ref="formRef" :model="formValue">
          <n-row :gutter="24">
            <n-col :span="12">
              <n-form-item label="常用预设">
                <n-select
                  clearable
                  placeholder="选择后可继续调整各项设置"
                  :options="generationPresetOptions"
                  @update:value="applyGenerationPreset"
                />
              </n-form-item>
            </n-col>
            <n-col :span="6" style="min-width: 200px">
              <n-form-item label="生成类型" path="title">
                <n-select
                  placeholder="请选择"
                  :options="selectList.genType"
                  v-model:value="formValue.genType"
                />
              </n-form-item>
            </n-col>

            <n-col :span="6" style="min-width: 200px">
              <n-form-item label="实体命名" path="varName">
                <n-input placeholder="请输入" v-model:value="formValue.varName" />
              </n-form-item>
            </n-col>

            <n-col :span="6" style="min-width: 200px">
              <n-form-item
                label="数据库"
                path="dbName"
                v-show="formValue.genType >= 10 && formValue.genType < 20"
              >
                <n-select
                  placeholder="请选择"
                  :options="selectList.db"
                  v-model:value="formValue.dbName"
                />
              </n-form-item>
            </n-col>

            <n-col :span="6" style="min-width: 200px">
              <n-form-item
                label="数据库表"
                path="tableName"
                v-show="formValue.genType >= 10 && formValue.genType < 20"
              >
                <n-select
                  filterable
                  tag
                  :loading="tablesLoading"
                  placeholder="请选择"
                  :options="tablesOption"
                  v-model:value="formValue.tableName"
                  @update:value="handleTableUpdateValue"
                  :disabled="formValue.dbName === ''"
                />
              </n-form-item>
            </n-col>

            <!-- 树表-->
            <template v-if="formValue.genType == 11">
              <n-col :span="6" style="min-width: 200px">
                <n-form-item path="title">
                  <template #label>
                    <div class="flex flex-row items-end"
                      >树名称字段
                      <n-tooltip trigger="hover">
                        <template #trigger>
                          <n-button strong text>
                            <template #icon>
                              <n-icon size="15" color="#2d8cf0">
                                <QuestionCircleOutlined />
                              </n-icon>
                            </template>
                          </n-button>
                        </template>
                        树节点的显示名称字段名， 如：`title`
                      </n-tooltip>
                    </div>
                  </template>
                  <n-select
                    filterable
                    tag
                    :loading="columnsLoading"
                    placeholder="请选择"
                    :options="columnsOption"
                    v-model:value="formValue.options.tree.titleColumn"
                  />
                </n-form-item>
              </n-col>

              <n-col :span="6" style="min-width: 200px">
                <n-form-item label="树表格样式" path="styleType">
                  <n-radio-group v-model:value="formValue.options.tree.styleType" name="styleType">
                    <n-radio
                      v-for="status in selectList.treeStyleType"
                      :key="status.value"
                      :value="status.value"
                      :label="status.label"
                      >{{ status.label }}</n-radio
                    >
                  </n-radio-group>
                </n-form-item>
              </n-col>
            </template>

            <!-- 树表-->

            <n-col :span="18">
              <n-form-item
                label="表格头部按钮组"
                path="tableName"
                v-show="formValue.genType >= 10 && formValue.genType < 20"
              >
                <n-checkbox-group v-model:value="formValue.options.headOps">
                  <n-space item-style="display: flex;">
                    <n-checkbox value="add" label="新增表单按钮" />
                    <n-checkbox value="batchDel" label="批量删除按钮" />
                    <n-checkbox value="export" label="导出按钮" />
                  </n-space>
                </n-checkbox-group>
              </n-form-item>
            </n-col>

            <n-col :span="24">
              <n-form-item
                label="表格列操作"
                path="columnOps"
                v-show="formValue.genType >= 10 && formValue.genType < 20"
              >
                <n-checkbox-group v-model:value="formValue.options.columnOps">
                  <n-space item-style="display: flex;">
                    <n-checkbox value="edit" label="编辑" />
                    <n-checkbox value="status" label="状态修改" />
                    <n-popover trigger="hover">
                      <template #trigger>
                        <n-icon size="15" class="tips-help-icon" color="#2d8cf0">
                          <QuestionCircleOutlined />
                        </n-icon>
                      </template>
                      <span>主表中存在`status`字段时才会生效</span>
                    </n-popover>
                    <n-checkbox value="del" label="删除" />
                    <n-checkbox value="view" label="详情页" />
                    <n-checkbox value="check" label="开启勾选列" />
                    <n-checkbox value="notFilterAuth" label="不过滤权限" />
                    <n-popover trigger="hover">
                      <template #trigger>
                        <n-icon size="15" class="tips-help-icon" color="#2d8cf0">
                          <QuestionCircleOutlined />
                        </n-icon>
                      </template>
                      <span>系统默认会过滤权限，勾选后强制不开启权限验证</span>
                    </n-popover>
                  </n-space>
                </n-checkbox-group>
              </n-form-item>
            </n-col>

            <n-col :span="24">
              <n-form-item
                label="高级设置"
                path="autoOps"
                v-show="formValue.genType >= 10 && formValue.genType < 20"
              >
                <n-checkbox-group v-model:value="formValue.options.autoOps">
                  <n-space item-style="display: flex;">
                    <n-checkbox value="genMenuPermissions" label="生成菜单权限" />
                    <n-checkbox value="runDao" label="生成前运行 [gf gen dao]" />
                    <n-popover trigger="hover">
                      <template #trigger>
                        <n-icon size="15" class="tips-help-icon" color="#2d8cf0">
                          <QuestionCircleOutlined />
                        </n-icon>
                      </template>
                      <span>如果你选择的表已经生成过dao相关代码，取消勾选可减少生成时间</span>
                    </n-popover>
                    <n-checkbox value="runService" label="生成后运行 [gf gen service]" />
                    <n-popover trigger="hover">
                      <template #trigger>
                        <n-icon size="15" class="tips-help-icon" color="#2d8cf0">
                          <QuestionCircleOutlined />
                        </n-icon>
                      </template>
                      <span>如果是插件模块，勾选后也会自动在对应插件下运行service相关代码生成</span>
                    </n-popover>
                    <n-checkbox
                      value="genFuncDict"
                      label="生成字典选项"
                      @click="handleCheckboxGenFuncDict"
                    />
                    <n-popover trigger="hover">
                      <template #trigger>
                        <n-icon size="15" class="tips-help-icon" color="#2d8cf0">
                          <QuestionCircleOutlined />
                        </n-icon>
                      </template>
                      <span>将表数据生成为数据选项，并注册到内置的方法字典</span>
                    </n-popover>
                    <n-checkbox value="forcedCover" label="强制覆盖" />
                    <n-popover trigger="hover">
                      <template #trigger>
                        <n-icon size="15" class="tips-help-icon" color="#2d8cf0">
                          <QuestionCircleOutlined />
                        </n-icon>
                      </template>
                      <span>强制覆盖所有需要生成的代码文件，但不包含菜单SQL文件</span>
                    </n-popover>
                  </n-space>
                </n-checkbox-group>
              </n-form-item>
            </n-col>

            <n-col :span="6" style="min-width: 200px" v-if="showMenuFields">
              <n-form-item path="pid">
                <template #label>
                  <span>上级菜单</span>
                  <n-button class="ml-2" text type="primary" strong @click="handleAddMenu"
                    >菜单管理</n-button
                  >
                </template>
                <n-tree-select
                  :options="optionMenuTree"
                  :value="formValue.options.menu.pid"
                  @update:value="handleUpdateMenuPid"
                />
              </n-form-item>
            </n-col>

            <n-col :span="6" style="min-width: 200px" v-if="generateMenu">
              <n-form-item label="菜单名称" path="tableComment">
                <n-input placeholder="请输入" v-model:value="formValue.tableComment" />
              </n-form-item>
            </n-col>

            <n-col :span="6" style="min-width: 200px" v-if="showMenuFields">
              <n-form-item label="菜单图标" path="menuIcon">
                <IconSelector style="width: 100%" v-model:value="formValue.options.menu.icon" />
              </n-form-item>
            </n-col>

            <n-col :span="6" style="min-width: 200px" v-if="showMenuFields">
              <n-form-item label="菜单排序" path="menuIcon">
                <n-input-number
                  style="width: 100%"
                  placeholder="请输入"
                  v-model:value="formValue.options.menu.sort"
                  clearable
                />
              </n-form-item>
            </n-col>
            <n-col v-if="generateMenu && formValue.addonName" :span="12">
              <n-text depth="3">菜单将随插件生成，重新编译后安装或更新插件即可同步。</n-text>
            </n-col>
          </n-row>
        </n-form>
      </n-card>

      <n-card
        :bordered="true"
        title="关联表设置"
        class="proCard mt-2"
        size="small"
        :segmented="{ content: true }"
        v-show="formValue.genType >= 10 && formValue.genType < 20"
      >
        <template #header-extra>
          <n-space>
            <n-button
              type="primary"
              @click="addJoin"
              :disabled="formValue.options?.join?.length >= 20"
              >新增关联表</n-button
            >
          </n-space>
        </template>

        <n-form ref="formRef" :model="formValue">
          <n-alert type="warning" :show-icon="false" v-if="formValue.options?.join?.length > 3"
            >关联表数量建议在三个以下</n-alert
          >
          <div class="mt-4"></div>
          <n-row v-for="join in joins" :key="join.uuid" :gutter="6">
            <n-col :span="6" style="min-width: 200px">
              <n-form-item label="关联表" path="join.linkTable">
                <n-select
                  filterable
                  tag
                  :loading="tablesLoading"
                  placeholder="请选择"
                  :options="linkTablesOption"
                  :value="join.linkTable"
                  @update:value="(value, option) => handleLinkTableUpdateValue(join, value, option)"
                  :disabled="formValue.dbName === ''"
                />
              </n-form-item>
            </n-col>

            <n-col :span="3" style="min-width: 100px">
              <n-form-item
                label="别名"
                path="join.alias"
                v-show="formValue.genType >= 10 && formValue.genType < 20"
              >
                <n-input
                  placeholder="请输入"
                  v-model:value="join.alias"
                  @update:value="updateJoinAlias"
                />

                <template #feedback> {{ joinAliasFeedback }}</template>
              </n-form-item>
            </n-col>

            <n-col :span="3" style="min-width: 100px">
              <n-form-item label="关联方式" path="join.linkMode">
                <n-select
                  placeholder="请选择"
                  :options="selectList.linkMode"
                  v-model:value="join.linkMode"
                />
              </n-form-item>
            </n-col>
            <n-col :span="5" style="min-width: 180px">
              <n-form-item label="关联字段" path="join.field">
                <n-select
                  filterable
                  tag
                  :loading="linkColumns[join.uuid]?.loading"
                  placeholder="请选择"
                  :options="linkColumns[join.uuid]?.options ?? []"
                  v-model:value="join.field"
                />
                <template v-if="linkColumns[join.uuid]?.error" #feedback>
                  {{ linkColumns[join.uuid].error }}
                </template>
              </n-form-item>
            </n-col>

            <n-col :span="5" style="min-width: 180px">
              <n-form-item label="主表关联字段" path="join.masterField">
                <n-select
                  filterable
                  tag
                  :loading="columnsLoading"
                  placeholder="请选择"
                  :options="columnsOption"
                  v-model:value="join.masterField"
                />
              </n-form-item>
            </n-col>

            <n-col :span="2" style="min-width: 50px">
              <n-space>
                <n-form-item label="操作" path="title">
                  <n-button @click="delJoin(join)" size="small" strong secondary type="error"
                    >移除</n-button
                  >
                </n-form-item>
              </n-space>
            </n-col>
          </n-row>
        </n-form>
      </n-card>
    </div>

    <MenuModal ref="menuModalRef" @reload-table="loadMenuTreeOption" />
    <SetFuncDict
      ref="setFuncDictRef"
      @update="handleUpdateFuncDict"
      :columnsOption="columnsOption"
    />
  </div>
</template>

<script lang="ts" setup>
  import { onBeforeUnmount, reactive, ref, computed, watch } from 'vue';
  import type { FormInst, SelectOption } from 'naive-ui';
  import { mergeColumns, newState, selectListObj, type joinAttr } from './model';
  import { ColumnList, TableSelect, ColumnSelect } from '@/api/develop/code';
  import { getRandomString } from '@/utils/charset';
  import IconSelector from '@/components/IconSelector/index.vue';
  import { QuestionCircleOutlined } from '@vicons/antd';
  import { getMenuList } from '@/api/system/menu';
  import { isLetterBegin } from '@/utils/is';
  import MenuModal from '@/views/permission/menu/menuModal.vue';
  import SetFuncDict from './SetFuncDict.vue';

  const quietRequest = { isShowErrorMessage: false };
  const maxLinkRequests = 3;
  const emit = defineEmits(['update:value', 'metadata-ready']);
  const formRef = ref<FormInst | null>(null);
  const menuModalRef = ref();
  const setFuncDictRef = ref();

  const tablesLoading = ref(false);
  const columnsLoading = ref(false);
  const tablesError = ref('');
  const columnsError = ref('');
  const menuError = ref('');
  const tablesOption = ref<SelectOption[]>([]);
  const columnsOption = ref<SelectOption[]>([]);
  const linkColumns = reactive<Record<string, LinkColumns>>({});
  const linkQueue: Array<() => Promise<void>> = [];
  let activeLinkRequests = 0;
  let tablesVersion = 0;
  let columnsVersion = 0;
  let menuVersion = 0;
  let metadataVersion = 0;
  let disposed = false;

  interface LinkColumns {
    options: SelectOption[];
    loading: boolean;
    error: string;
  }

  const rootMenu = { id: 0, key: 0, label: '根目录', pid: 0, title: '根目录', type: 1 };
  const optionMenuTree = ref([rootMenu]);

  interface Props {
    value?: any;
    selectList: any;
  }

  const props = withDefaults(defineProps<Props>(), {
    value: () => newState(null),
    selectList: () => selectListObj,
  });

  const formValue = computed({
    get() {
      return props.value;
    },
    set(value) {
      emit('update:value', value);
    },
  });

  const generationPresetOptions = [
    { label: '基础 CRUD', value: 'basic' },
    { label: 'CRUD + 菜单权限', value: 'menu' },
    { label: '树形 CRUD', value: 'tree' },
  ];

  function applyGenerationPreset(value: string | null) {
    if (!value) return;
    const options = formValue.value.options;
    const presets = {
      basic: {
        headOps: ['add', 'batchDel', 'export'],
        columnOps: ['edit', 'del', 'view', 'status', 'check'],
        autoOps: ['runDao', 'runService'],
      },
      menu: {
        headOps: ['add', 'batchDel', 'export'],
        columnOps: ['edit', 'del', 'view', 'status', 'check'],
        autoOps: ['genMenuPermissions', 'runDao', 'runService'],
      },
      tree: {
        headOps: ['add'],
        columnOps: ['edit', 'del', 'view'],
        autoOps: ['genMenuPermissions', 'runDao', 'runService'],
      },
    } as const;
    const preset = presets[value as keyof typeof presets];
    if (!preset) return;
    options.headOps = [...preset.headOps];
    options.columnOps = [...preset.columnOps];
    options.autoOps = [...preset.autoOps];
    if (value === 'tree') formValue.value.genType = 11;
  }

  const generateMenu = computed(() =>
    formValue.value.options?.autoOps?.includes('genMenuPermissions')
  );
  const showMenuFields = computed(() => generateMenu.value && !formValue.value.addonName);
  const dbContext = computed(() => ({
    form: formValue.value,
    id: formValue.value.id,
    dbName: formValue.value.dbName,
  }));
  const joins = computed<joinAttr[]>(() => (formValue.value.options?.join ?? []).filter(Boolean));
  const linkTargets = computed(() =>
    joins.value.map((join) => ({ join, uuid: join.uuid, table: join.linkTable, alias: join.alias }))
  );
  const linkTablesOption = computed(() => {
    const selected = new Set(joins.value.map((join) => join.linkTable));
    return tablesOption.value.map((option) => ({
      ...option,
      disabled: option.disabled || selected.has(String(option.value)),
    }));
  });
  const loadError = computed(() => {
    const error = tablesError.value || columnsError.value || menuError.value;
    return (
      error ||
      (Object.values(linkColumns).some((state) => state.error) ? '部分关联表字段加载失败' : '')
    );
  });

  const metadataState = computed(() => {
    const needsMain = formValue.value.genType >= 10 && formValue.value.genType < 20;
    const mainReady =
      !needsMain ||
      (!columnsLoading.value && !columnsError.value && columnsOption.value.length > 0);
    const linksReady = joins.value.every((join) => {
      const state = linkColumns[join.uuid];
      return Boolean(
        join.linkTable &&
        join.alias &&
        state &&
        !state.loading &&
        !state.error &&
        state.options.length &&
        Array.isArray(join.columns) &&
        join.columns.length
      );
    });
    return {
      ready: mainReady && linksReady,
      error: loadError.value,
    };
  });

  watch(
    dbContext,
    () => {
      tablesOption.value = [];
      void loadTableOptions();
    },
    { immediate: true }
  );
  watch(
    [dbContext, () => formValue.value.tableName],
    () => {
      columnsOption.value = [];
      void loadMainColumns();
    },
    { immediate: true }
  );
  watch(
    [dbContext, linkTargets],
    (current, previousValue) => {
      const [context, targets] = current;
      const previousContext = previousValue?.[0];
      const previousTargets = previousValue?.[1] ?? [];
      const previous = new Map(previousTargets.map((target) => [target.uuid, target]));
      for (const target of targets) {
        const old = previous.get(target.uuid);
        previous.delete(target.uuid);
        if (
          context === previousContext &&
          old?.join === target.join &&
          old.table === target.table &&
          old.alias === target.alias
        ) {
          continue;
        }
        delete linkColumns[target.uuid];
        queueLinkColumns(target);
      }
      for (const uuid of previous.keys()) delete linkColumns[uuid];
    },
    { immediate: true }
  );
  watch([() => formValue.value.id, showMenuFields], loadMenuTreeOption, { immediate: true });
  watch(metadataState, (state) => emit('metadata-ready', state.ready, state.error || ''), {
    immediate: true,
  });
  onBeforeUnmount(() => {
    disposed = true;
    metadataVersion++;
    linkQueue.length = 0;
  });

  function reloadOptions() {
    metadataVersion++;
    tablesOption.value = [];
    columnsOption.value = [];
    for (const uuid of Object.keys(linkColumns)) delete linkColumns[uuid];
    void loadTableOptions();
    void loadMainColumns();
    void loadMenuTreeOption();
    for (const target of linkTargets.value) queueLinkColumns(target);
  }

  defineExpose({ reloadOptions });

  async function loadMenuTreeOption() {
    const version = ++menuVersion;
    menuError.value = '';
    if (!showMenuFields.value) return;
    try {
      const options = await getMenuList(undefined, quietRequest);
      if (!disposed && version === menuVersion) {
        optionMenuTree.value = [rootMenu, ...(options?.list ?? [])];
      }
    } catch (error: any) {
      if (!disposed && version === menuVersion) {
        menuError.value = `菜单选项加载失败：${error?.message || '请稍后重新加载'}`;
      }
    }
  }

  async function loadTableOptions() {
    const context = dbContext.value;
    const version = ++tablesVersion;
    const isCurrent = () => !disposed && context === dbContext.value && version === tablesVersion;
    tablesLoading.value = !!context.dbName;
    tablesError.value = '';
    if (!context.dbName) return;
    try {
      const options = await TableSelect({ name: context.dbName }, quietRequest);
      if (isCurrent() && Array.isArray(options) && options.length) tablesOption.value = options;
    } catch (error: any) {
      if (isCurrent())
        tablesError.value = `数据库表选项加载失败：${error?.message || '请稍后重新加载'}`;
    } finally {
      if (isCurrent()) tablesLoading.value = false;
    }
  }

  async function loadMainColumns() {
    const context = dbContext.value;
    const table = context.form.tableName;
    const version = ++columnsVersion;
    const isCurrent = () =>
      !disposed &&
      context === dbContext.value &&
      table === context.form.tableName &&
      version === columnsVersion;
    columnsLoading.value = !!(context.dbName && table);
    columnsError.value = '';
    if (!columnsLoading.value) return;
    try {
      const options = await loadColumnOptions(context.dbName, table);
      if (isCurrent()) columnsOption.value = options;
    } catch (error: any) {
      if (isCurrent())
        columnsError.value = `主表字段加载失败：${error?.message || '请稍后重新加载'}`;
    } finally {
      if (isCurrent()) columnsLoading.value = false;
    }
  }

  async function loadColumnOptions(dbName: string, table: string): Promise<SelectOption[]> {
    const options = await ColumnSelect({ name: dbName, table }, quietRequest);
    if (!Array.isArray(options) || !options.length) throw new Error('未返回字段选项');
    return options;
  }

  async function loadLinkColumns(dbName: string, table: string, alias: string, previous: unknown) {
    const columns = await ColumnList({ name: dbName, table, isLink: 1, alias }, quietRequest);
    return mergeColumns(columns, Array.isArray(previous) ? previous : []);
  }

  function queueLinkColumns({
    join,
    uuid,
    table,
  }: {
    join: joinAttr;
    uuid: string;
    table: string;
  }) {
    const context = dbContext.value;
    if (!uuid || !table || !context.dbName) return;
    const state = reactive<LinkColumns>({
      options: [],
      loading: true,
      error: '',
    });
    const metadataLoadVersion = metadataVersion;
    const alias = join.alias;
    linkColumns[uuid] = state;
    const isCurrent = () =>
      !disposed &&
      metadataLoadVersion === metadataVersion &&
      context === dbContext.value &&
      join.linkTable === table &&
      join.alias === alias &&
      linkColumns[uuid] === state &&
      join.uuid === uuid &&
      join.linkTable === table &&
      joins.value.find((item) => item.uuid === uuid) === join;

    linkQueue.push(async () => {
      if (!isCurrent()) return;
      try {
        const options = await loadColumnOptions(context.dbName, table);
        if (isCurrent()) {
          state.options = options;
          const columns = await loadLinkColumns(context.dbName, table, alias, join.columns);
          if (isCurrent()) {
            join.columns = columns;
            state.loading = false;
          }
        }
      } catch (error: any) {
        if (isCurrent())
          state.error = `关联表 ${table} 字段加载失败：${error?.message || '请稍后重新加载'}`;
      } finally {
        if (isCurrent()) state.loading = false;
      }
    });
    loadQueuedLinks();
  }

  function loadQueuedLinks() {
    while (activeLinkRequests < maxLinkRequests && linkQueue.length) {
      const load = linkQueue.shift()!;
      activeLinkRequests++;
      void load().finally(() => {
        activeLinkRequests--;
        loadQueuedLinks();
      });
    }
  }

  function handleTableUpdateValue(_value, option) {
    formValue.value.varName = option?.defVarName ?? '';
    formValue.value.daoName = option?.daoName ?? '';
    formValue.value.tableComment = option?.defTableComment ?? '';
  }

  function addJoin() {
    formValue.value.options.join ??= [];
    formValue.value.options.join.push({
      uuid: getRandomString(16, true),
      linkTable: '',
      alias: '',
      linkMode: 1,
      field: '',
      masterField: '',
      daoName: '',
      columns: [],
    });
  }

  function delJoin(join: joinAttr) {
    const index = formValue.value.options.join.indexOf(join);
    if (index >= 0) {
      delete linkColumns[join.uuid];
      formValue.value.options.join.splice(index, 1);
    }
  }

  function handleLinkTableUpdateValue(
    join: joinAttr,
    value: string | null,
    option: SelectOption | null
  ) {
    const table = value ?? '';
    if (table !== join.linkTable) {
      delete linkColumns[join.uuid];
      join.field = '';
      join.columns = [];
      join.alias = String(option?.defAlias ?? '');
      join.daoName = String(option?.daoName ?? '');
      join.linkTable = table;
      queueLinkColumns({ join, uuid: join.uuid, table });
    } else {
      queueLinkColumns({ join, uuid: join.uuid, table });
    }
  }

  const joinAliasFeedback = ref('');
  function updateJoinAlias(value: string) {
    if (value.length < 3) {
      joinAliasFeedback.value = '别名不能小于3位';
      return;
    }

    if (!isLetterBegin(value)) {
      joinAliasFeedback.value = '别名必须以字母开头';
      return;
    }
    joinAliasFeedback.value = '';
  }

  function handleUpdateMenuPid(value: string | number | Array<string | number> | null) {
    formValue.value.options.menu.pid = value;
  }

  function handleAddMenu() {
    menuModalRef.value.openModal();
  }

  function handleCheckboxGenFuncDict() {
    if (formValue.value.options.autoOps.includes('genFuncDict')) {
      setFuncDictRef.value.openModal(formValue.value.options.funcDict);
    }
  }

  function handleUpdateFuncDict(value) {
    formValue.value.options.funcDict = value;
  }
</script>

<style lang="less" scoped>
  ::v-deep(.default_text_value) {
    color: var(--n-tab-text-color-active);
  }
  ::v-deep(.tips-help-icon) {
    margin-left: -16px;
    margin-top: 5px;
    display: block;
  }
</style>
