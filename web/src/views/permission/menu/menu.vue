<template>
  <div>
    <div class="n-layout-page-header" v-if="!isModal">
      <n-card :bordered="false" title="菜单管理">
        在这里可以管理编辑系统下的所有菜单导航和分配相应的菜单权限
      </n-card>
    </div>
    <n-grid
      cols="1 s:1 m:1 l:3 xl:3 2xl:3"
      responsive="screen"
      :x-gap="12"
    >
      <n-gi span="1">
        <n-card :segmented="{ content: true }" :bordered="false" size="small" class="proCard">
          <template #header>
            <n-space>
              <n-button type="info" icon-placement="left" @click="openCreateDrawer">
                <template #icon>
                  <div class="flex items-center">
                    <n-icon size="14">
                      <PlusOutlined />
                    </n-icon>
                  </div>
                </template>
                添加菜单
              </n-button>
              <n-button
                type="info"
                icon-placement="left"
                @click="openChildCreateDrawer"
                :disabled="formParams.id == 0"
              >
                <template #icon>
                  <div class="flex items-center">
                    <n-icon size="14">
                      <PlusOutlined />
                    </n-icon>
                  </div>
                </template>
                添加子菜单
              </n-button>
              <n-button
                type="error"
                icon-placement="left"
                :disabled="checkedKeys.length === 0"
                @click="handleBatchDelete"
              >
                批量删除{{ checkedKeys.length ? `（${checkedKeys.length}）` : '' }}
              </n-button>
              <n-button type="primary" icon-placement="left" @click="packHandle">
                全部{{ expandedKeys.length ? '收起' : '展开' }}
                <template #icon>
                  <div class="flex items-center">
                    <n-icon size="14">
                      <AlignLeftOutlined />
                    </n-icon>
                  </div>
                </template>
              </n-button>
            </n-space>
          </template>
          <div class="w-full menu">
            <n-input type="text" v-model:value="pattern" placeholder="输入菜单名称或权限路径搜索">
              <template #suffix>
                <n-icon size="18" class="cursor-pointer">
                  <SearchOutlined />
                </n-icon>
              </template>
            </n-input>
            <div class="py-3 menu-list">
              <template v-if="loading">
                <div class="flex items-center justify-center py-4">
                  <n-spin size="medium" />
                </div>
              </template>
              <template v-else>
                <n-tree
                  block-line
                  checkable
                  :virtual-scroll="true"
                  :pattern="pattern"
                  :filter="filterTreeNode"
                  :data="treeOption"
                  :expandedKeys="expandedKeys"
                  :checked-keys="checkedKeys"
                  style="max-height: 650px; overflow: hidden"
                  @update:selected-keys="selectedTree"
                  @update:checked-keys="onCheckedKeys"
                  @update:expanded-keys="onExpandedKeys"
                />
              </template>
            </div>
          </div>
        </n-card>
      </n-gi>
      <n-gi span="2">
        <n-card :segmented="{ content: true }" :bordered="false" size="small" class="proCard">
          <template #header>
            <n-space>
              <n-icon size="18">
                <FormOutlined />
              </n-icon>
              <span>编辑菜单{{ treeItemTitle ? `：${treeItemTitle}` : '' }}</span>
            </n-space>
          </template>

          <n-result
            v-show="formParams.id == 0"
            status="info"
            title="提示"
            description="从菜单列表中选择一项进行编辑"
          />
          <EditForm
            v-if="formParams.id > 0"
            v-model:formParams="formParams"
            v-model:treeOption="treeOption"
            @reloadTable="loadTreeOption"
          />
        </n-card>
      </n-gi>
    </n-grid>
    <AddModal ref="addModalRef" v-model:treeOption="treeOption" @reloadTable="loadTreeOption" />
  </div>
</template>
<script lang="ts" setup>
  import { computed, onMounted, ref, unref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { AlignLeftOutlined, FormOutlined, PlusOutlined, SearchOutlined } from '@vicons/antd';
  import { DeleteMenu, getMenuList } from '@/api/system/menu';
  import { newState, State, loadOptions } from '@/views/permission/menu/model';
  import EditForm from '@/views/permission/menu/editForm.vue';
  import AddModal from '@/views/permission/menu/addModal.vue';

  const addModalRef = ref();
  const dialog = useDialog();
  const message = useMessage();
  const loading = ref(false);
  const treeOption = ref([]);
  const checkedKeys = ref<number[]>([]);
  const pattern = ref('');
  const expandedKeys = ref([]);
  const formParams = ref<State>(newState(null));
  const treeItemTitle = computed(() => {
    if (formParams.value.id > 0) {
      return formParams.value.label + ' #' + formParams.value.id;
    }
    return '';
  });
  const isModal = defineModel<boolean>('isModal', { default: false });

  function openCreateDrawer() {
    addModalRef.value.openModal(null);
  }

  function openChildCreateDrawer() {
    const state = newState(null);
    state.pid = formParams.value.id;
    state.type = formParams.value.type;
    addModalRef.value.openModal(state);
  }

  function onCheckedKeys(
    keys: number[],
    _options: any[],
    meta: { node: any; action: 'check' | 'uncheck' }
  ) {
    const checked = new Set(keys.map(Number));
    const nodeId = Number(meta.node.key ?? meta.node.id);
    const shouldCheck = meta.action === 'check';
    if (shouldCheck) checked.add(nodeId);
    else checked.delete(nodeId);

    const visitDescendants = (node: any) => {
      for (const child of node.children ?? []) {
        const id = Number(child.key ?? child.id);
        if (shouldCheck) checked.add(id);
        else checked.delete(id);
        visitDescendants(child);
      }
    };
    visitDescendants(meta.node);

    const normalizeParents = (nodes: any[]): void => {
      for (const node of nodes) {
        const children = node.children ?? [];
        normalizeParents(children);
        if (children.length > 0) {
          const id = Number(node.key ?? node.id);
          if (children.every((child: any) => checked.has(Number(child.key ?? child.id)))) {
            checked.add(id);
          } else {
            checked.delete(id);
          }
        }
      }
    };
    normalizeParents(treeOption.value);
    checkedKeys.value = [...checked];
  }

  function handleBatchDelete() {
    const ids = [...checkedKeys.value];
    if (ids.length === 0) return;

    dialog.warning({
      title: '确认批量删除',
      content: `确定删除已勾选的 ${ids.length} 个菜单吗？已勾选项会全部删除，包括当前筛选条件下隐藏的菜单；如存在未勾选子菜单，服务端会拒绝整批操作。`,
      positiveText: '删除',
      negativeText: '取消',
      onPositiveClick: async () => {
        try {
          await DeleteMenu({ id: ids });
          message.success('删除成功');
        } finally {
          checkedKeys.value = checkedKeys.value.filter((key) => !ids.includes(key));
          await loadTreeOption();
        }
      },
    });
  }

  function selectedTree(keys: number[], option: any[]) {
    let item = null;
    if (keys.length) {
      item = option[0];
    }
    formParams.value = newState(item);
  }

  function packHandle() {
    if (expandedKeys.value.length) {
      expandedKeys.value = [];
    } else {
      expandedKeys.value = unref(treeOption).map((item: any) => item.key as string) as [];
    }
  }

  function onExpandedKeys(keys) {
    expandedKeys.value = keys;
  }

  // 按名称和权限搜索
  function filterTreeNode(pattern: string, node: any) {
    if (!pattern) return true;
    const searchText = pattern.toLowerCase();

    const label = (node.label || node.title || '').toLowerCase();
    if (label.includes(searchText)) {
      return true;
    }

    const permissions = node.permissions || '';
    if (permissions) {
      const permissionsLower = permissions.toLowerCase();
      if (permissionsLower.includes(searchText)) {
        return true;
      }
    }
    return false;
  }

  // 加载菜单选项树
  function loadTreeOption() {
    const needLoading = treeOption.value.length == 0;
    if (needLoading) {
      loading.value = true;
    }

    getMenuList()
      .then((res) => {
        treeOption.value = res.list && res.list.length > 0 ? res.list : [];
        const existingIds = new Set<number>();
        const collectIds = (nodes: any[]) => {
          for (const node of nodes) {
            existingIds.add(Number(node.id ?? node.key));
            if (node.children?.length) collectIds(node.children);
          }
        };
        collectIds(treeOption.value);
        checkedKeys.value = checkedKeys.value.filter((key) => existingIds.has(Number(key)));
        if (formParams.value.id > 0 && !existingIds.has(formParams.value.id)) {
          formParams.value = newState(null);
        }
      })
      .finally(() => {
        if (needLoading) {
          loading.value = false;
        }
      });
  }

  onMounted(() => {
    loadTreeOption();
    loadOptions();
  });
</script>
