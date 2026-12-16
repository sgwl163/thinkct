import { cloneDeep } from 'lodash-es';
import { computed, h, ref } from 'vue';
import { fallbackSrc } from '@/utils/hotgo';
import { isUrl } from '@/utils/is';
import { NIcon, NIconWrapper, NImage, NText } from 'naive-ui';
import { getIconComponent } from '@/utils/icons';
import { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

// 后端的“已安装”表示插件处于启用状态，筛选仍使用原字典值。
const regularStatuses = [2, 1, 3, 4];
function statusLabel(status: number) {
  return status === 1 ? '已启用' : dict.getLabel('addonsInstallStatus', status);
}

const statusOptions = computed(() => {
  const options = dict.getOptionUnRef('addonsInstallStatus');
  return regularStatuses.flatMap((status) => {
    const option = options.find((item) => Number(item.value) === status);
    return option ? [{ ...option, label: statusLabel(status) }] : [];
  });
});

export const genInfoObj = {
  label: '',
  name: '',
  group: 1,
  extend: ['resourcePublic', 'resourceTemplate'],
  version: 'v1.0.0',
  brief: '',
  description: '',
  author: '',
};

export function newState(state) {
  if (state !== null) {
    return cloneDeep(state);
  }
  return cloneDeep(genInfoObj);
}

export const columns = [
  {
    title: '图标',
    key: 'logo',
    width: 68,
    render(row) {
      if (isUrl(row.logo)) {
        return h(NImage, { width: 36, height: 36, src: row.logo, fallbackSrc: fallbackSrc() });
      }
      return h(
        NIconWrapper,
        { size: 36, borderRadius: 8 },
        {
          default: () => h(NIcon, { size: 24, component: getIconComponent(row.logo) }),
        }
      );
    },
  },
  {
    title: '插件名称',
    key: 'name',
    minWidth: 100,
    render(row) {
      return h('div', [
        h('div', row.label || row.name),
        h(NText, { depth: 3 }, { default: () => row.name }),
      ]);
    },
  },
  {
    title: '介绍',
    key: 'brief',
    minWidth: 400,
    ellipsis: { tooltip: true },
    render(row) {
      return row.brief || '—';
    },
  },
  {
    title: '作者',
    key: 'author',
    width: 120,
    ellipsis: { tooltip: true },
    render(row) {
      return row.author || '—';
    },
  },
  {
    title: '版本',
    key: 'version',
    width: 160,
    render(row) {
      if (
        ![1, 3, 9].includes(row.installStatus) ||
        !row.installVersion ||
        row.installVersion === row.version
      ) {
        return row.version;
      }
      return h('div', [
        h('div', `当前 ${row.version}`),
        h(NText, { type: 'warning' }, { default: () => `已装 ${row.installVersion}` }),
      ]);
    },
  },
  {
    title: '插件状态',
    key: 'installStatus',
    width: 180,
    render(row) {
      if (row.pendingBuild) return h(NText, { type: 'warning' }, { default: () => '待编译' });
      const label = statusLabel(row.installStatus);
      if (regularStatuses.includes(row.installStatus)) return label;
      return h(NText, { type: 'warning' }, { default: () => label || '状态异常' });
    },
  },
];

export const schemas = ref<FormSchema[]>([
  {
    field: 'name',
    component: 'NInput',
    label: '插件名称',
    componentProps: {
      placeholder: '请输入插件名称或包名',
    },
    rules: [{ trigger: ['blur'] }],
  },
  {
    field: 'group',
    component: 'NSelect',
    label: '分组',
    componentProps: {
      placeholder: '请选择分组',
      options: dict.getOption('addonsGroupOptions'),
    },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '插件状态',
    componentProps: {
      placeholder: '请选择状态',
      options: statusOptions,
    },
  },
]);

export function loadOptions() {
  dict.loadOptions(['addonsGroupOptions', 'addonsInstallStatus', 'addonsExtend']);
}
