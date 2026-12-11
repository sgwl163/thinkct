import { cloneDeep } from 'lodash-es';
import { isJsonString } from '@/utils/is';

export const genFileObj = {
  meth: 1,
  content: '',
  path: '',
  required: true,
};

export interface joinAttr {
  uuid: string;
  linkTable: string;
  alias: string;
  linkMode: number;
  field: string;
  masterField: string;
  daoName: string;
  columns: any;
}

export const genInfoObj = {
  id: 0,
  genType: 10,
  genTemplate: null,
  varName: '',
  options: {
    headOps: ['add', 'batchDel', 'export'],
    columnOps: ['edit', 'del', 'view', 'status', 'check'],
    autoOps: ['genMenuPermissions', 'runDao', 'runService'],
    join: [],
    menu: {
      pid: 0,
      icon: 'MenuOutlined',
      sort: 0,
    },
    tree: {
      titleColumn: null,
      styleType: 1,
    },
    funcDict: {
      valueColumn: null,
      labelColumn: null,
    },
    presetStep: {
      formGridCols: 1,
    },
  },
  dbName: '',
  tableName: '',
  tableComment: '',
  daoName: '',
  masterColumns: [],
  addonName: null,
  status: 2,
  createdAt: '',
  updatedAt: '',
};

export const selectListObj = {
  db: [],
  genType: [],
  status: [],
  tables: [],
  formMode: [],
  formRole: [],
  dictMode: [],
  whereMode: [],
  buildMeth: [],
  tableAlign: [],
  treeStyleType: [],
};

export function newState(state) {
  if (state !== null) {
    return cloneDeep(state);
  }
  return cloneDeep(genInfoObj);
}

export const formGridColsOptions = [
  {
    value: 1,
    label: '一行一列',
  },
  {
    value: 2,
    label: '一行两列',
  },
  {
    value: 3,
    label: '一行三列',
  },
  {
    value: 4,
    label: '一行四列',
  },
];

export const formGridSpanOptions = [
  {
    value: 1,
    label: '占一列位置',
  },
  {
    value: 2,
    label: '占两列位置',
  },
  {
    value: 3,
    label: '占三列位置',
  },
  {
    value: 4,
    label: '占四列位置',
  },
];

// 格式化列字段
export function formatColumns(columns: unknown) {
  if (typeof columns === 'string' && isJsonString(columns)) {
    columns = JSON.parse(columns);
  }
  if (!Array.isArray(columns)) return [];

  const fields = columns.filter((column) => typeof column?.name === 'string' && column.name);
  for (const column of fields) {
    if (!column.formGridSpan) column.formGridSpan = 1;
    if (!column.align) column.align = 'left';
    if (!column.width || column.width < 1) column.width = null;
  }
  return fields;
}

export function mergeColumns(columns: unknown, previous: any[]) {
  const formatted = formatColumns(columns);
  if (!formatted.length) throw new Error('未返回有效字段');

  return formatted.map((column) => {
    const existing = previous.find(
      (item) => item?.name === column.name && item?.dataType === column.dataType
    );
    return existing ?? column;
  });
}
