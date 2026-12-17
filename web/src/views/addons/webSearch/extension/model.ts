import { computed, ref } from 'vue';
import type { FormRules } from 'naive-ui';
import { cloneDeep } from 'lodash-es';
import type { FormSchema } from '@/components/Form';
import type { ExtensionRule, ExtensionRow } from '@/api/addons/webSearch/extension';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();
const audienceKey = 'WebSearchExtensionAudience';
const modeKey = 'WebSearchExtensionMatchMode';
const statusKey = 'sys_normal_disable';

export function loadOptions() {
  dict.loadOptions([audienceKey, modeKey, statusKey]);
}

export const audiences = dict.getOption(audienceKey);
export const modes = dict.getOption(modeKey);
export const statuses = computed(() =>
  dict.getOptionUnRef(statusKey).map((option) => ({
    ...option,
    value: Number(option.value),
  }))
);
export const devices = computed(() => audiences.value.filter((option) => option.value !== 'all'));

export class State implements ExtensionRule {
  id = 0;
  name = '';
  audience = 'all';
  matchMode = 'exact';
  keywords = '';
  position = 1;
  content = '';
  sidebarContent = '';
  sort = 0;
  status = 1;

  constructor(state?: Partial<ExtensionRule>) {
    if (state) Object.assign(this, state);
  }
}

export function newState(rule?: ExtensionRule) {
  // 服务端详情只返回可编辑字段；统一创建新状态，避免组件间共享对象引用。
  return cloneDeep(new State(rule));
}

export const rules: FormRules = {
  name: { required: true, whitespace: true, message: '请输入规则名称', trigger: 'blur' },
  keywords: {
    required: true,
    whitespace: true,
    message: '请输入关键词或正则表达式',
    trigger: 'blur',
  },
  position: {
    required: true,
    type: 'integer',
    min: 1,
    max: 10,
    message: '请填写 1 到 10 的整数',
    trigger: 'change',
  },
  sort: { required: true, type: 'integer', min: 0, message: '请填写非负整数', trigger: 'change' },
};

export const schemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '搜索',
    componentProps: { placeholder: '规则名称或关键词', clearable: true },
  },
  {
    field: 'audience',
    component: 'NSelect',
    label: '访客',
    componentProps: { options: audiences, clearable: true },
  },
  {
    field: 'matchMode',
    component: 'NSelect',
    label: '匹配方式',
    componentProps: { options: modes, clearable: true },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '状态',
    componentProps: { options: statuses, clearable: true },
  },
]);

export const columns = [
  { title: 'ID', key: 'id', width: 72 },
  { title: '规则名称', key: 'name', width: 180, ellipsis: { tooltip: true } },
  {
    title: '访客',
    key: 'audience',
    width: 110,
    render: (row: ExtensionRow) => dict.getLabel(audienceKey, row.audience),
  },
  {
    title: '匹配方式',
    key: 'matchMode',
    width: 105,
    render: (row: ExtensionRow) => dict.getLabel(modeKey, row.matchMode),
  },
  { title: '关键词 / 表达式', key: 'keywords', width: 220, ellipsis: { tooltip: true } },
  {
    title: '展示位置',
    key: 'position',
    width: 165,
    render: (row: ExtensionRow) =>
      [row.hasContent && `第 ${row.position} 条前`, row.hasSidebarContent && '右栏']
        .filter(Boolean)
        .join('、') || '—',
  },
  { title: '排序', key: 'sort', width: 80 },
  {
    title: '状态',
    key: 'status',
    width: 85,
    render: (row: ExtensionRow) => dict.getLabel(statusKey, row.status),
  },
];
