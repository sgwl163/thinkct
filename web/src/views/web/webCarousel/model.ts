import { cloneDeep } from 'lodash-es';
import { FormSchema } from '@/components/Form';
import { defRangeShortcuts } from '@/utils/dateUtil';
import { renderImage, renderOptionTag } from '@/utils';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export class State {
  public id = 0; // 轮播ID
  public title = ''; // 标题
  public description = ''; // 描述
  public ctaText = ''; // 按钮文字
  public ctaLink = ''; // 按钮链接
  public color = 'emerald-blue'; // 配色主题
  public image = ''; // 图片
  public alt = ''; // 图片替代文本
  public aspectRatio = '16/9'; // 图片宽高比
  public showTitle = 1; // 是否显示标题内容
  public sort = 0; // 排序
  public status = 1; // 状态
  public createdAt = ''; // 创建时间
  public updatedAt = ''; // 更新时间
  public deletedAt = ''; // 删除时间

  constructor(state?: Partial<State>) {
    if (state) {
      Object.assign(this, state);
    }
  }
}

export function newState(state: State | Record<string, any> | null): State {
  if (state !== null) {
    if (state instanceof State) {
      return cloneDeep(state);
    }
    return new State(state);
  }
  return new State();
}

// 表单验证规则
export const rules = {
  title: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入标题',
  },
  ctaText: {
    required: false,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入按钮文字',
  },
  ctaLink: {
    required: false,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入按钮链接',
  },
  color: {
    required: false,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入配色主题',
  },
  image: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入图片',
  },
  alt: {
    required: false,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入图片替代文本',
  },
  aspectRatio: {
    required: false,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入图片宽高比',
  },
  sort: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'number',
    message: '请输入排序',
  },
  status: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'number',
    message: '请输入状态',
  },
};

// 表格搜索表单
export const schemas = ref<FormSchema[]>([
  {
    field: 'id',
    component: 'NInputNumber',
    label: '轮播ID',
    componentProps: {
      placeholder: '请输入轮播ID',
      onUpdateValue: (e: any) => {
        console.log(e);
      },
    },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '状态',
    defaultValue: null,
    componentProps: {
      placeholder: '请选择状态',
      options: dict.getOption('sys_normal_disable'),
      onUpdateValue: (e: any) => {
        console.log(e);
      },
    },
  },
  {
    field: 'createdAt',
    component: 'NDatePicker',
    label: '创建时间',
    componentProps: {
      type: 'datetimerange',
      clearable: true,
      shortcuts: defRangeShortcuts(),
      onUpdateValue: (e: any) => {
        console.log(e);
      },
    },
  },
]);

// 表格列
export const columns = [
  {
    title: '轮播ID',
    key: 'id',
    align: 'left',
    width: -1,
  },
  {
    title: '图片',
    key: 'image',
    align: 'left',
    width: 100,
    render(row: State) {
      return renderImage(row.image);
    },
  },
  {
    title: '标题',
    key: 'title',
    align: 'left',
    width: -1,
  },
  {
    title: '按钮文字',
    key: 'ctaText',
    align: 'left',
    width: -1,
  },
  {
    title: '排序',
    key: 'sort',
    align: 'left',
    width: -1,
  },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: -1,
    render(row: State) {
      return renderOptionTag('sys_normal_disable', row.status);
    },
  },
  {
    title: '创建时间',
    key: 'createdAt',
    align: 'left',
    width: -1,
  },
  {
    title: '更新时间',
    key: 'updatedAt',
    align: 'left',
    width: -1,
  },
];

// 加载字典数据选项
export function loadOptions() {
  dict.loadOptions(['sys_normal_disable']);
}