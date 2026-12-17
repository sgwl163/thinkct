<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="已收录内容">
        停用的文档会保留在后台，并从公开搜索结果中移除。
      </n-card>
    </div>
    <n-card :bordered="false" class="proCard">
      <template v-if="canList">
        <BasicForm @register="register" @submit="search" @reset="search" @keyup.enter="search" />
        <BasicTable
          ref="actionRef"
          :columns="columns"
          :action-column="canManage ? actionColumn : undefined"
          :request="loadDataTable"
          :row-key="(row) => row.id"
          :scroll-x="canManage ? 1890 : 1660"
          :resize-height-offset="-10000"
        >
          <template #tableTitle>
            <n-space>
              <n-button
                v-if="hasPermission(['/webSearch/document/edit'])"
                type="primary"
                @click="editor?.openModal()"
              >
                新增文档
              </n-button>
              <n-button @click="reload">刷新</n-button>
            </n-space>
          </template>
        </BasicTable>
      </template>
      <n-empty v-else description="没有查看已收录内容的权限" />
    </n-card>
    <DocumentEditor ref="editor" @saved="reload" />
  </div>
</template>

<script lang="ts" setup>
  import { computed, h, onMounted, reactive, ref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicForm, useForm } from '@/components/Form';
  import { BasicTable, TableAction } from '@/components/Table';
  import { usePermission } from '@/hooks/web/usePermission';
  import { Delete, List, Status, type DocumentListParams, type SearchDocument } from '@/api/addons/webSearch/document';
  import { canChangeStatus, columns, disabled, indexed, loadOptions, searchSchemas } from './model';
  import DocumentEditor from './edit.vue';

  const { hasPermission } = usePermission();
  const message = useMessage();
  const dialog = useDialog();
  const canList = computed(() => hasPermission(['/webSearch/document/list']));
  const canManage = computed(() =>
    ['/webSearch/document/view', '/webSearch/document/status', '/webSearch/document/delete'].some(
      (permission) => hasPermission([permission])
    )
  );
  const actionRef = ref<InstanceType<typeof BasicTable>>();
  const editor = ref<InstanceType<typeof DocumentEditor>>();
  const pending = reactive(new Set<number>());
  const [register, { getFieldsValue }] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 86,
    schemas: searchSchemas,
  });
  onMounted(loadOptions);

  const actionColumn = {
    title: '操作',
    key: 'action',
    width: 230,
    fixed: 'right' as const,
    render(row: SearchDocument) {
      const canEdit =
        canChangeStatus(row.status) && hasPermission(['/webSearch/document/edit']);
      const isIndexed = row.status === indexed;
      const busy = pending.has(row.id);
      return h(TableAction, {
        style: 'button',
        actions: [
          {
            label: canEdit ? '编辑' : '查看',
            type: canEdit ? 'primary' : 'default',
            auth: ['/webSearch/document/view'],
            disabled: busy,
            onClick: () => editor.value?.openModal(row.id),
          },
          {
            label: isIndexed ? '停用' : '恢复索引',
            type: isIndexed ? 'warning' : 'success',
            auth: ['/webSearch/document/status'],
            ifShow: canChangeStatus(row.status),
            disabled: busy,
            onClick: () => changeStatus(row),
          },
          {
            label: '删除',
            type: 'error',
            auth: ['/webSearch/document/delete'],
            disabled: busy,
            onClick: () => confirmDelete(row),
          },
        ],
      });
    },
  };

  function loadDataTable(page: Pick<DocumentListParams, 'page' | 'pageSize'>) {
    return List({ ...getFieldsValue(), ...page });
  }

  function search() {
    return actionRef.value?.reload({ page: 1 });
  }

  function reload() {
    return actionRef.value?.reload();
  }

  async function changeStatus(row: SearchDocument) {
    if (pending.has(row.id)) return;
    pending.add(row.id);
    const status = row.status === indexed ? disabled : indexed;
    try {
      await Status({ id: row.id, status });
      message.success(status === indexed ? '已恢复索引' : '文档已停用');
      await search();
    } catch {
      // The HTTP client displays the error.
    } finally {
      pending.delete(row.id);
    }
  }

  function confirmDelete(row: SearchDocument) {
    if (pending.has(row.id)) return;
    dialog.warning({
      title: '确认永久删除文档？',
      content: `将删除「${row.title || row.url}」及其正文和图片记录。此操作不可撤销。`,
      positiveText: '删除',
      negativeText: '取消',
      async onPositiveClick() {
        if (pending.has(row.id)) return false;
        pending.add(row.id);
        try {
          await Delete({ id: row.id });
          message.success('文档已删除');
          await search();
        } catch {
          return false;
        } finally {
          pending.delete(row.id);
        }
      },
    });
  }
</script>
