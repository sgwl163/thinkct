<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="扩展管理">
        根据搜索词和访客设备，在搜索第一页的自然结果前或右栏展示内容。同一位置按排序值从小到大展示，排序相同时按
        ID 升序展示。
      </n-card>
    </div>
    <n-card :bordered="false" class="proCard">
      <BasicForm
        ref="searchFormRef"
        @register="register"
        @submit="search"
        @reset="search"
        @keyup.enter="search"
      />
      <BasicTable
        ref="actionRef"
        :open-checked="hasPermission(['/webSearch/extension/delete'])"
        :columns="columns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :action-column="actionColumn"
        :scroll-x="1300"
        :resize-height-offset="-10000"
        :checked-row-keys="checkedIds"
        @update:checked-row-keys="checkedIds = $event"
      >
        <template #tableTitle>
          <n-space>
            <n-button
              v-if="hasPermission(['/webSearch/extension/edit'])"
              type="primary"
              @click="editor.openModal()"
              >添加规则</n-button
            >
            <n-button
              v-if="hasPermission(['/webSearch/extension/preview'])"
              @click="preview.openModal()"
              >匹配预览</n-button
            >
            <n-button
              v-if="hasPermission(['/webSearch/extension/delete'])"
              type="error"
              :disabled="!checkedIds.length"
              @click="deleteRules(checkedIds)"
              >批量删除</n-button
            >
          </n-space>
        </template>
      </BasicTable>
    </n-card>
    <Edit ref="editor" @saved="reload" @preview="preview.openModal($event)" />
    <Preview ref="preview" />
  </div>
</template>

<script lang="ts" setup>
  import { h, onMounted, reactive, ref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicForm, useForm } from '@/components/Form';
  import { BasicTable, TableAction } from '@/components/Table';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useDictStore } from '@/store/modules/dict';
  import { Delete, List, Status, type ExtensionRow } from '@/api/addons/webSearch/extension';
  import { columns, loadOptions, schemas } from './model';
  import Edit from './edit.vue';
  import Preview from './preview.vue';

  const message = useMessage();
  const dialog = useDialog();
  const dict = useDictStore();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref();
  const editor = ref();
  const preview = ref();
  const checkedIds = ref<number[]>([]);
  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 86,
    schemas,
  });
  onMounted(loadOptions);

  const actionColumn = reactive({
    width: 212,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(row: ExtensionRow) {
      const nextStatus = row.status === 1 ? 2 : 1;
      return h(TableAction, {
        style: 'button',
        actions: [
          {
            label: hasPermission(['/webSearch/extension/edit']) ? '编辑' : '查看',
            // 已有规则必须先通过详情接口加载，编辑权限单独控制保存。
            auth: ['/webSearch/extension/view'],
            onClick: () => editor.value.openModal(row.id),
          },
          {
            label: dict.getLabel('sys_normal_disable', nextStatus),
            auth: ['/webSearch/extension/status'],
            onClick: async () => {
              await Status({ id: row.id, status: nextStatus });
              message.success('状态已更新');
              reload();
            },
          },
          {
            label: '删除',
            auth: ['/webSearch/extension/delete'],
            onClick: () => deleteRules([row.id]),
          },
        ],
      });
    },
  });

  function loadDataTable(page: { page: number; pageSize: number }) {
    checkedIds.value = [];
    return List({ ...searchFormRef.value?.formModel, ...page });
  }
  function search() {
    actionRef.value?.reload({ page: 1 });
  }
  function reload() {
    actionRef.value?.reload();
  }
  function deleteRules(ids: number[]) {
    if (!ids.length) return;
    dialog.warning({
      title: '确认删除扩展规则？',
      content: `将删除 ${ids.length} 条规则，此操作不可撤销。`,
      positiveText: '删除',
      negativeText: '取消',
      onPositiveClick: async () => {
        await Delete({ ids });
        message.success('规则已删除');
        search();
      },
    });
  }
</script>
