import { computed, h } from 'vue';
import type { FormItemRule } from 'naive-ui';
import type { FormSchema } from '@/components/Form';
import type { DocumentDetail, SearchDocument } from '@/api/addons/webSearch/document';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();
export const statusKey = 'WebSearchDocumentStatus';
export const indexed = 1;
export const disabled = 2;

export function loadOptions() {
  dict.loadOptions([statusKey]);
}

const statuses = computed(() =>
  (dict.checkOptionValue(statusKey) ?? []).map(({ label, value }) => ({ label, value: Number(value) }))
);
const initialStatuses = computed(() => statuses.value.filter(({ value }) => canChangeStatus(value)));

export function canChangeStatus(status: number) {
  return status === indexed || status === disabled;
}

export function statusLabel(status: number) {
  return dict.getLabel(statusKey, status) || `状态 ${status}`;
}

export class State {
  siteId: number | null = null;
  url = '';
  title = '';
  snippet = '';
  language = '';
  publishedAt: string | null = null;
  status = indexed;
  content = '';

  constructor(detail?: DocumentDetail) {
    if (detail) {
      const { siteId, url, title, snippet, language, publishedAt, status, content } = detail;
      Object.assign(this, {
        siteId,
        url,
        title,
        snippet,
        language,
        publishedAt: publishedAt || null,
        status,
        content,
      });
    }
  }
}

export function newState(detail?: DocumentDetail) {
  return new State(detail);
}

const encoder = new TextEncoder();
const textLength = (value: string) => Array.from(value).length;
const bytes = (value: string) => encoder.encode(value).length;

const requiredText = (message: string): FormItemRule => ({
  required: true,
  whitespace: true,
  message,
  trigger: 'blur',
});

export function editorSchemas(isNew: boolean): FormSchema[] {
  return [
    {
      field: 'siteId',
      component: 'NInputNumber',
      label: '站点 ID',
      rules: [{ required: true, type: 'integer', min: 1, message: '请输入有效的站点 ID' }],
      componentProps: { min: 1, precision: 0, placeholder: '输入已启用的搜索站点 ID' },
    },
    {
      field: 'url',
      component: 'NInput',
      label: '文档 URL',
      rules: [{
        required: true,
        validator: (_rule, value: string) => /^https?:\/\//i.test(value?.trim() ?? ''),
        message: '请输入完整的 HTTP 或 HTTPS URL',
        trigger: 'blur',
      } satisfies FormItemRule],
      componentProps: { placeholder: 'https://example.org/path', maxlength: 2048, countGraphemes: bytes },
    },
    {
      field: 'title',
      component: 'NInput',
      label: '标题',
      rules: [requiredText('请输入文档标题')],
      componentProps: { maxlength: 500, countGraphemes: textLength },
    },
    {
      field: 'snippet',
      component: 'NInput',
      label: '摘要',
      componentProps: { type: 'textarea', rows: 2, maxlength: 1000, countGraphemes: textLength },
    },
    {
      field: 'language',
      component: 'NInput',
      label: '语言',
      componentProps: { placeholder: '例如 zh-CN', maxlength: 20, countGraphemes: textLength },
    },
    { field: 'publishedAt', label: '发布时间', slot: 'publishedAt' },
    isNew
      ? { field: 'status', component: 'NSelect', label: '初始状态', componentProps: { options: initialStatuses, clearable: false } }
      : { field: 'status', label: '索引状态', slot: 'status' },
    {
      field: 'content',
      component: 'NInput',
      label: '正文',
      rules: [requiredText('请输入文档正文')],
      componentProps: {
        type: 'textarea',
        maxlength: 100000,
        countGraphemes: textLength,
        showCount: true,
        autosize: { minRows: 7, maxRows: 12 },
      },
    },
  ];
}

export const searchSchemas: FormSchema[] = [
  {
    field: 'keyword',
    component: 'NInput',
    label: '标题 / URL',
    componentProps: { placeholder: '输入标题或 URL', maxlength: 200 },
  },
  {
    field: 'siteId',
    component: 'NInputNumber',
    label: '站点 ID',
    componentProps: { min: 1, precision: 0, placeholder: '按站点筛选' },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '索引状态',
    componentProps: { options: statuses },
  },
];

export const columns = [
  { title: '文档 ID', key: 'id', width: 90 },
  { title: '站点 ID', key: 'siteId', width: 100 },
  {
    title: '标题',
    key: 'title',
    width: 240,
    ellipsis: { tooltip: true },
    render: (row: SearchDocument) => row.title || '—',
  },
  {
    title: 'URL',
    key: 'url',
    width: 360,
    ellipsis: { tooltip: true },
    render: (row: SearchDocument) =>
      /^https?:\/\//i.test(row.url)
        ? h('a', { href: row.url, target: '_blank', rel: 'noopener noreferrer' }, row.url)
        : row.url,
  },
  { title: '摘要', key: 'snippet', width: 300, ellipsis: { tooltip: true }, render: (row: SearchDocument) => row.snippet || '—' },
  { title: '语言', key: 'language', width: 100, render: (row: SearchDocument) => row.language || '—' },
  { title: '索引状态', key: 'status', width: 110, render: (row: SearchDocument) => statusLabel(row.status) },
  { title: '发布时间', key: 'publishedAt', width: 180, render: (row: SearchDocument) => row.publishedAt || '—' },
  { title: '抓取时间', key: 'fetchedAt', width: 180, render: (row: SearchDocument) => row.fetchedAt || '—' },
];
