<template>
  <div>
    <n-card :bordered="false" class="proCard" title="插件管理">
      <BasicForm
        @register="register"
        @submit="reloadTable"
        @reset="reloadTable"
        ref="searchFormRef"
      />

      <BasicTable
        :columns="tableColumns"
        :request="loadDataTable"
        :row-key="(row) => row.name"
        ref="actionRef"
        :actionColumn="actionColumn"
        :scroll-x="800"
      >
        <template #tableTitle>
          <n-space>
            <n-button v-if="permissions.includes('/addons/build')" type="primary" @click="addTable">
              <template #icon>
                <n-icon>
                  <PlusOutlined />
                </n-icon>
              </template>
              创建新插件
            </n-button>
            <n-button
              v-if="permissions.includes('/addons/uploadZip')"
              :loading="uploading"
              @click="zipInput?.click()"
              >上传源码 ZIP</n-button
            >
            <input ref="zipInput" type="file" accept=".zip" hidden @change="uploadZip" />
          </n-space>
        </template>
      </BasicTable>
      <SettingsModal
        v-if="settingsName && permissions.includes('/addons/settings')"
        :key="settingsName"
        :name="settingsName"
        :can-save="permissions.includes('/addons/saveSettings')"
        @close="settingsName = ''"
        @refresh="reloadTable"
      />
      <n-modal
        :show="!!removal"
        preset="dialog"
        type="error"
        :title="`${removal?.action === 'purge' ? '卸载插件' : '删除插件源码'} · ${removal?.name}`"
        :mask-closable="false"
        :closable="false"
        :close-on-esc="false"
      >
        <n-space vertical v-if="removal">
          <n-alert type="error" :show-icon="false">
            卸载将删除该插件的全部源码，包括新增和修改过的文件。请先确认已停止插件实例和后台工作进程。
          </n-alert>
          <div>即将删除 {{ removal.files.length }} 个插件源码文件。</div>
          <n-scrollbar class="removal-items">
            <div v-for="(item, index) in removal.items" :key="index">{{ item }}</div>
            <div v-for="file in removal.files" :key="file.path">{{ file.path }}</div>
          </n-scrollbar>
          <n-checkbox v-model:checked="stopped" :disabled="removing">
            我确认所有实例和后台工作进程（workers）均已停止
          </n-checkbox>
        </n-space>
        <template #action>
          <n-button :disabled="removing" @click="removal = null">取消</n-button>
          <n-button type="error" :disabled="!stopped" :loading="removing" @click="executeRemoval">
            {{ removal?.action === 'purge' ? '确认卸载插件' : '确认删除源码' }}
          </n-button>
        </template>
      </n-modal>
      <n-modal
        v-model:show="showModal"
        :closable="!formBtnLoading"
        :close-on-esc="!formBtnLoading"
        :mask-closable="false"
        :show-icon="false"
        preset="dialog"
        title="创建新插件"
        :style="{
          width: dialogWidth,
        }"
      >
        <n-alert :show-icon="false" type="info"> 创建后将在服务端生成插件源码并自动注册。 </n-alert>
        <n-form
          :model="formParams"
          ref="formRef"
          label-placement="left"
          :label-width="80"
          class="py-4"
        >
          <n-form-item label="插件标签" path="label">
            <n-input placeholder="请输入" v-model:value="formParams.label" />
            <template #feedback>列表显示名称，最多 20 个字符</template>
          </n-form-item>

          <n-form-item label="插件包名" path="name">
            <n-input placeholder="请输入" v-model:value="formParams.name" />
            <template #feedback> 仅限英文字母和下划线，建议小写，如 hgexample </template>
          </n-form-item>

          <n-form-item label="功能分组" path="group">
            <n-select
              placeholder="请选择"
              :options="dict.getOptionUnRef('addonsGroupOptions')"
              v-model:value="formParams.group"
            />
          </n-form-item>

          <n-form-item label="扩展功能" path="extend">
            <n-checkbox-group v-model:value="formParams.extend">
              <n-space item-style="display: flex;">
                <n-checkbox
                  :value="option.value"
                  :label="option.label"
                  v-for="option in dict.getOptionUnRef('addonsExtend')"
                  :key="option"
                />
              </n-space>
            </n-checkbox-group>
          </n-form-item>

          <n-form-item label="版本" path="version">
            <n-input placeholder="请输入" v-model:value="formParams.version" />
          </n-form-item>

          <n-form-item label="简介" path="brief">
            <n-input placeholder="请输入" v-model:value="formParams.brief" />
          </n-form-item>

          <n-form-item label="使用说明" path="description">
            <n-input
              type="textarea"
              placeholder="使用说明"
              v-model:value="formParams.description"
            />
          </n-form-item>

          <n-form-item label="作者" path="author">
            <n-input placeholder="请输入" v-model:value="formParams.author" />
          </n-form-item>
        </n-form>

        <template #action>
          <n-space>
            <n-button :disabled="formBtnLoading" @click="showModal = false">取消</n-button>
            <n-button type="info" :loading="formBtnLoading" @click="confirmForm">确认创建</n-button>
          </n-space>
        </template>
      </n-modal>
    </n-card>
  </div>
</template>

<script lang="ts" setup>
  import { computed, h, onMounted, reactive, ref } from 'vue';
  import { NIcon, NSwitch, useMessage, useDialog } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import {
    List,
    Build,
    UnInstall,
    Purge,
    Delete,
    Install,
    Upgrade,
    UploadZip,
    PackSource,
  } from '@/api/develop/addons';
  import { PlusOutlined } from '@vicons/antd';
  import { newState, schemas, columns, loadOptions } from './model';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import { useAsyncRouteStoreWidthOut } from '@/store/modules/asyncRoute';
  import { useUserStoreWidthOut } from '@/store/modules/user';
  import router from '@/router';

  import SettingsModal from './SettingsModal.vue';

  const settingsName = ref('');
  const statusLoading = ref(new Set<string>());
  const permissions = ref<string[]>([]);
  const zipInput = ref<HTMLInputElement>();
  const uploading = ref(false);
  const dict = useDictStore();
  const asyncRouteStore = useAsyncRouteStoreWidthOut();
  const userStore = useUserStoreWidthOut();
  const dialog = useDialog();
  const message = useMessage();
  const showModal = ref(false);
  const formBtnLoading = ref(false);
  const formRef: any = ref(null);
  const actionRef = ref();
  const formParams = ref<any>();
  const searchFormRef = ref<any>();
  const dialogWidth = computed(() => {
    return adaModalWidth();
  });

  const tableColumns = computed(() =>
    columns.map((column) =>
      column.key === 'installStatus'
        ? {
            ...column,
            render(record) {
              const status = record.installStatus;
              if (status === 1 || status === 3) {
                const enabled = status === 1;
                const can = (action: string) => permissions.value.includes(`/addons/${action}`);
                return h(NSwitch, {
                  value: enabled,
                  loading: statusLoading.value.has(record.name),
                  disabled:
                    statusLoading.value.has(record.name) || !can(enabled ? 'uninstall' : 'install'),
                  'aria-label': enabled ? '停用插件' : '启用插件',
                  onUpdateValue: (value: boolean) => {
                    if (value === enabled || statusLoading.value.has(record.name)) return;
                    statusLoading.value.add(record.name);
                    confirmAction(
                      record,
                      value ? '启用' : '停用',
                      value ? Install : UnInstall,
                      value ? '' : '停用会保留插件数据。',
                      () => statusLoading.value.delete(record.name)
                    );
                  },
                });
              }
              return column.render(record);
            },
          }
        : column
    )
  );

  const actionColumn = reactive({
    width: 380,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record) {
      if (record.pendingBuild) return '请手动构建发布后刷新';
      const {
        name,
        installStatus: status,
        version,
        installVersion,
        canUpgrade,
        sourceScope,
      } = record;
      const can = (action: string) => permissions.value.includes(`/addons/${action}`);
      const sameVersion = !!version && installVersion === version;
      const installed = status === 1 || status === 3;
      const installLabel = status === 3 ? '启用' : '安装';
      const upgradeLabel = status === 9 ? '重试升级' : '升级';
      const actions = [
        {
          label: '配置',
          type: 'primary',
          ifShow: !!record.hasSettings && can('settings'),
          onClick: () => (settingsName.value = name),
        },
        {
          label: installLabel,
          type: 'success',
          ifShow: can('install') && [2, 4].includes(status),
          onClick: () => confirmAction(record, installLabel, Install),
        },
        {
          label: upgradeLabel,
          type: 'primary',
          ifShow:
            can('upgrade') &&
            (status === 9 || (installed && installVersion !== version && canUpgrade === true)),
          onClick: () =>
            confirmAction(
              record,
              upgradeLabel,
              Upgrade,
              `${installVersion} → ${version}。请先停止旧实例并备份数据，升级后保留启停状态。`
            ),
        },
        {
          label: '卸载',
          type: 'error',
          disabled: status !== 3,
          title: status !== 3 ? '请先停用插件后再卸载' : undefined,
          ifShow: can('purge') && [1, 3].includes(status),
          onClick: () => previewRemoval(name, 'purge'),
        },
        {
          label: '重试卸载',
          type: 'error',
          ifShow: status === 6 && can('purge'),
          onClick: () => previewRemoval(name, 'purge'),
        },
        {
          label: '重试卸载',
          type: 'error',
          ifShow: status === 7 && can('purge'),
          onClick: () => previewRemoval(name, 'purge'),
        },
      ];
      const more = [
        {
          key: 'sync',
          label: '同步菜单',
          ifShow: status === 1 && sameVersion && can('upgrade'),
          run: () => confirmAction(record, '同步菜单', Upgrade),
        },
        {
          key: 'packSource',
          label: '打包源码',
          ifShow: !!sourceScope?.trim() && can('packSource'),
          run: () => handlePack(name),
        },
        {
          key: 'delete',
          label: '删除源码',
          ifShow: status === 4 && can('delete'),
          run: () => previewRemoval(name, 'delete'),
        },
      ].filter((item) => item.ifShow);
      return h(TableAction as any, {
        actions,
        dropDownActions: more,
        select: (key: string) => more.find((item) => item.key === key)?.run(),
      });
    },
  });

  async function handlePack(name: string) {
    try {
      await PackSource({ name });
    } catch (error) {
      message.error(error instanceof Error ? error.message : '插件源码打包失败');
    }
  }

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas,
  });

  const loadDataTable = async (res) => {
    const data = await List({ ...res, ...searchFormRef.value?.formModel });
    permissions.value = data.permissions ?? [];
    return data;
  };

  function reloadTable() {
    actionRef.value.reload();
  }

  async function uploadZip(event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file || uploading.value) return;
    if (!file.name.toLowerCase().endsWith('.zip') || !file.size || file.size > 160 * 1024 * 1024) {
      message.warning('请选择非空且不超过 160 MiB 的源码 ZIP 文件');
      return;
    }
    uploading.value = true;
    try {
      const { name, version, scope, pendingBuild } = await UploadZip(file);
      if (pendingBuild) {
        reloadTable();
        dialog.info({
          title: `${name} ${version} · 待编译`,
          content: '源码已导入并注册。请手动构建发布后端和管理端，再刷新列表安装。',
        });
        return;
      }
      const label = `${name} ${version}`;
      const preview = scope ? `源码范围：${scope}。` : '';
      if (!permissions.value.includes('/addons/install')) {
        dialog.info({
          title: `源码 ZIP 校验结果（${label}）`,
          content: preview + '当前账号没有安装权限。',
        });
        return;
      }
      confirmAction(
        { name, label },
        '安装',
        Install,
        preview + '将使用当前服务已编译的同版本插件。'
      );
    } catch {
      reloadTable();
    } finally {
      uploading.value = false;
    }
  }

  function confirmAction(
    record: Recordable,
    action: string,
    request: typeof Install,
    note = '',
    onFinish?: () => void
  ) {
    const prompt = dialog.warning({
      title: `${action} · ${record.label || record.name}`,
      content: `${note}完成后请重启服务。`,
      positiveText: `确认${action}`,
      negativeText: '取消',
      onPositiveClick: async () => {
        prompt.loading = true;
        try {
          await request({ name: record.name });
          if (action === '停用' || action === '启用') {
            const initialRoute = router.currentRoute.value;
            const isAddonRoute = (route) => {
              const name = String(route.name || '');
              const prefix = `addons_${record.name}`;
              return (
                name === prefix || name.startsWith(`${prefix}_`) || name.startsWith(`${prefix}/`)
              );
            };
            const fromAddon = initialRoute.matched.some(isAddonRoute);
            if (action === '启用') {
              message.success('插件已启用，请重启服务后加载插件路由');
              return;
            }
            const previousRoutes = asyncRouteStore.getRouters();
            try {
              const userInfo = await userStore.GetInfo();
              const routes = await asyncRouteStore.generateRoutes(userInfo);
              previousRoutes.forEach((route: any) => {
                if (route.name && router.hasRoute(route.name)) {
                  router.removeRoute(route.name);
                }
              });
              routes.forEach((route: any) => router.addRoute(route));
              asyncRouteStore.setDynamicAddedRoute(true);
              const currentRoute = router.currentRoute.value;
              if (currentRoute.matched.some(isAddonRoute)) {
                await router.replace('/');
              } else if (currentRoute.fullPath === initialRoute.fullPath) {
                await router.replace({
                  path: currentRoute.path,
                  query: currentRoute.query,
                  hash: currentRoute.hash,
                });
              }
              message.success('插件已停用，菜单和权限已刷新');
            } catch (refreshError) {
              message.error('插件已停用，但菜单刷新失败，请重新登录以刷新权限和路由');
              throw refreshError;
            }
            return;
          }
          message.success(`${action}成功，请重启服务`);
        } catch {
          // 由 HTTP 客户端提示错误，刷新后按最新状态重试。
        } finally {
          prompt.loading = false;
          onFinish?.();
          reloadTable();
        }
      },
      onNegativeClick: () => onFinish?.(),
      onClose: () => onFinish?.(),
    });
  }

  const removalActions = { purge: Purge, delete: Delete };
  type RemovalAction = keyof typeof removalActions;
  const removal = ref<{
    action: RemovalAction;
    name: string;
    digest: string;
    items: string[];
    files: { path: string }[];
  } | null>(null);
  const removing = ref(false);
  const stopped = ref(false);
  async function previewRemoval(name: string, action: RemovalAction) {
    if (removing.value || removal.value) return;
    removing.value = true;
    try {
      const {
        digest,
        items,
        files = [],
      } = await removalActions[action]({
        name,
        digest: '',
        confirmed: false,
      });
      if (!digest?.trim() || !Array.isArray(items) || !items.length) {
        message.error('未获取到有效的操作清单，请重新预览');
        return;
      }
      stopped.value = false;
      removal.value = {
        action,
        name,
        digest,
        items,
        files,
      };
    } catch {
      reloadTable();
    } finally {
      removing.value = false;
    }
  }

  async function executeRemoval() {
    if (!removal.value || !stopped.value || removing.value) return;
    const { action, name, digest } = removal.value;
    removing.value = true;
    try {
      await removalActions[action]({
        name,
        digest,
        confirmed: true,
      });
      message.success(
        action === 'purge'
          ? '插件已卸载，插件源码已删除，插件表和业务数据已保留'
          : '插件源码已删除，请重新构建并部署'
      );
    } catch {
      // HTTP 客户端显示错误，重试时必须重新预览。
    } finally {
      removal.value = null;
      removing.value = false;
      reloadTable();
    }
  }

  function addTable() {
    showModal.value = true;
    formParams.value = newState(null);
  }

  async function confirmForm() {
    if (formBtnLoading.value) return;
    formBtnLoading.value = true;
    try {
      await formRef.value.validate();
      await Build(formParams.value);
      showModal.value = false;
      message.success('插件已创建。如未显示，请在服务重启后刷新列表。');
      reloadTable();
    } catch {
      // 表单和 HTTP 客户端分别提示校验及请求错误。
    } finally {
      formBtnLoading.value = false;
    }
  }

  onMounted(loadOptions);
</script>

<style lang="less" scoped>
  .removal-items {
    max-height: 40vh;
    overflow-wrap: anywhere;
  }
</style>
