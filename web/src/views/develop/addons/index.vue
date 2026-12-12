<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="插件管理">
        可在浏览器中提交维护任务、核对预览、导入和下载私有插件 ZIP。维护期间服务可能暂时不可用。
        <n-text v-if="maintenanceEnabled === false" type="warning"
          >插件维护未启用，请联系系统管理员。</n-text
        >
      </n-card>
    </div>

    <n-card :bordered="false" class="proCard">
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
        :row-key="(row) => row.name"
        ref="actionRef"
        :actionColumn="actionColumn"
        @update:checked-row-keys="onCheckedRow"
        :scroll-x="1090"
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
            <n-button v-if="canTrackMaintenance" @click="maintenanceRef?.openStatus()"
              >维护任务</n-button
            >
            <n-button
              v-if="canTrackMaintenance && permissions.includes(maintenancePaths.upload)"
              @click="maintenanceRef?.openUpload()"
              >导入插件 ZIP</n-button
            >
          </n-space>
        </template>
      </BasicTable>
      <Maintenance
        :enabled="maintenanceEnabled === true"
        :permissions="permissions"
        ref="maintenanceRef"
        @done="reloadTable"
      />

      <n-modal
        v-model:show="showModal"
        :mask-closable="false"
        :show-icon="false"
        preset="dialog"
        title="创建新插件"
        :style="{
          width: dialogWidth,
        }"
      >
        <n-alert :show-icon="false" type="info">
          注意：插件创建成功后会在服务端对应的项目目录中生成插件模块文件，并自动注册到当前项目中。
        </n-alert>
        <n-form
          :model="formParams"
          ref="formRef"
          label-placement="left"
          :label-width="80"
          class="py-4"
        >
          <n-form-item label="插件标签" path="label">
            <n-input placeholder="请输入" v-model:value="formParams.label" />
            <template #feedback>显示在插件列表中的模块名称. 不要超过20个字符</template>
          </n-form-item>

          <n-form-item label="插件包名" path="name">
            <n-input placeholder="请输入" v-model:value="formParams.name" />
            <template #feedback>
              系统按照此名称创建和查找插件定义， 只能英文和下划线组成，建议全部小写，例如：hgexample
            </template>
          </n-form-item>

          <n-form-item label="功能分组" path="group">
            <n-select
              placeholder="请选择"
              :options="dict.getOptionUnRef('addonsGroupOptions')"
              v-model:value="formParams.group"
              :on-update:value="onUpdateValueGroup"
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
            <template #feedback>此版本号用于插件的版本更新</template>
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
            <template #feedback>详细介绍插件的功能和使用方法</template>
          </n-form-item>

          <n-form-item label="作者" path="author">
            <n-input placeholder="请输入" v-model:value="formParams.author" />
          </n-form-item>
        </n-form>

        <template #action>
          <n-space>
            <n-button @click="() => (showModal = false)">取消</n-button>
            <n-button type="info" :loading="formBtnLoading" @click="confirmForm">确认创建</n-button>
          </n-space>
        </template>
      </n-modal>
    </n-card>
  </div>
</template>

<script lang="ts" setup>
  import { computed, h, onMounted, reactive, ref } from 'vue';
  import { NIcon, useMessage, useDialog, useNotification } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { List, Build, UnInstall, Install, Upgrade, maintenancePaths } from '@/api/develop/addons';
  import { PlusOutlined } from '@vicons/antd';
  import { newState, schemas, columns, loadOptions } from './model';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';

  import Maintenance from './maintenance.vue';

  const permissions = ref<string[]>([]);
  const maintenanceRef = ref<InstanceType<typeof Maintenance>>();
  const maintenanceEnabled = ref<boolean>();
  const canTrackMaintenance = computed(
    () => maintenanceEnabled.value && permissions.value.includes(maintenancePaths.status)
  );
  const dict = useDictStore();
  const dialog = useDialog();
  const message = useMessage();
  const notification = useNotification();
  const showModal = ref(false);
  const formBtnLoading = ref(false);
  const formRef: any = ref(null);
  const actionRef = ref();
  const formParams = ref<any>();
  const checkedIds = ref([]);
  const searchFormRef = ref<any>();
  const dialogWidth = computed(() => {
    return adaModalWidth();
  });

  const actionColumn = reactive({
    width: 365,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '安装模块',
            onClick: handleInstall.bind(null, record),
            ifShow: () => {
              return record.installStatus !== 1 && permissions.value.includes('/addons/install');
            },
          },
          {
            type: 'warning',
            label: '更新配置',
            onClick: handleUpgrade.bind(null, record),
            ifShow: () => {
              return record.installStatus === 1 && permissions.value.includes('/addons/upgrade');
            },
          },
          {
            type: 'error',
            label: '仅停用（保留数据）',
            onClick: handleUnInstall.bind(null, record),
            ifShow: () => {
              return record.installStatus === 1 && permissions.value.includes('/addons/uninstall');
            },
          },
          {
            label: '维护',
            ifShow: () =>
              maintenanceEnabled.value && permissions.value.includes(maintenancePaths.inventory),
            onClick: () => maintenanceRef.value?.open(record.name),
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

  function onCheckedRow(rowKeys) {
    checkedIds.value = rowKeys;
  }

  const loadDataTable = async (res) => {
    const data = await List({ ...res, ...searchFormRef.value?.formModel });
    permissions.value = data.permissions ?? [];
    maintenanceEnabled.value = data.maintenanceEnabled;
    return data;
  };

  function reloadTable() {
    actionRef.value.reload();
  }

  function handleInstall(record: Recordable) {
    dialog.info({
      title: '提示',
      content: '你确定要安装 【' + record.label + '】 模块？安装成功后需要重启服务才能生效！',
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        Install(record).then((_res) => {
          message.success('操作成功');
          reloadTable();
        });
      },
    });
  }

  function handleUpgrade(record: Recordable) {
    dialog.warning({
      title: '提示',
      content: '你确定要更新 【' + record.label + '】 模块？更新成功后需要重启服务才能生效！',
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        Upgrade(record).then((_res) => {
          message.success('操作成功');
          reloadTable();
        });
      },
    });
  }

  function handleUnInstall(record: Recordable) {
    dialog.error({
      title: '仅停用，保留数据',
      content: '停用【' + record.label + '】会保留插件数据，不会创建离线卸载任务。重启服务后生效。',
      positiveText: '确认停用',
      negativeText: '取消',
      onPositiveClick: () => {
        UnInstall(record).then((_res) => {
          message.success('操作成功');
          reloadTable();
        });
      },
    });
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
        dialog.info({
          title: '提示',
          content:
            '你确定要提交生成吗？热编译生成后如果列表自动刷新没有出现新插件请等几秒刷新即可。否则请手动重启服务后刷新页面！',
          positiveText: '确定',
          negativeText: '取消',
          onPositiveClick: () => {
            Build(formParams.value).then((_res) => {
              showModal.value = false;
              buildSuccessNotify();
            });
          },
        });
      } else {
        message.error('请填写完整信息');
      }
      formBtnLoading.value = false;
    });
  }

  function onUpdateValueGroup(value) {
    formParams.value.group = value;
  }

  function buildSuccessNotify() {
    let count = 10;
    const n = notification.success({
      title: '插件构建成功',
      content: `如果你使用的热编译，页面将在 ${count} 秒后自动刷新插件列表即可生效。否则请手动重启服务后刷新页面！`,
      duration: 10000,
      closable: false,
      onAfterEnter: () => {
        const minusCount = () => {
          count--;
          n.content = `如果你使用的热编译，页面将在 ${count} 秒后自动刷新插件列表即可生效。否则请手动重启服务后刷新页面！`;
          if (count > 0) {
            window.setTimeout(minusCount, 1000);
          }
        };
        window.setTimeout(minusCount, 1000);
      },
      onAfterLeave: () => {
        location.reload();
      },
    });
  }

  onMounted(async () => {
    loadOptions();
  });
</script>

<style lang="less" scoped></style>
