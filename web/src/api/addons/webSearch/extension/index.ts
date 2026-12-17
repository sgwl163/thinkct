import { http } from '@/utils/http/axios';

export interface ExtensionRule {
  id: number;
  name: string;
  audience: string;
  matchMode: string;
  keywords: string;
  position: number;
  content: string;
  sidebarContent: string;
  sort: number;
  status: number;
}

export interface ExtensionRow extends Omit<ExtensionRule, 'content' | 'sidebarContent'> {
  hasContent: boolean;
  hasSidebarContent: boolean;
  updatedAt?: string;
}

export interface PreviewResult {
  matchedCount: number;
  extensions: (Pick<
    ExtensionRule,
    'name' | 'audience' | 'position' | 'content' | 'sidebarContent'
  > & { id: string })[];
}

export function List(params: Record<string, unknown>) {
  return http.request({ url: '/webSearch/extension/list', method: 'get', params });
}

export function View(params: { id: number }) {
  return http.request<ExtensionRule>({ url: '/webSearch/extension/view', method: 'get', params });
}

export function Edit(params: ExtensionRule) {
  return http.request({ url: '/webSearch/extension/edit', method: 'POST', params });
}

export function Delete(params: { ids: number[] }) {
  return http.request({ url: '/webSearch/extension/delete', method: 'POST', params });
}

export function Status(params: { id: number; status: number }) {
  return http.request({ url: '/webSearch/extension/status', method: 'POST', params });
}

export function Preview(params: {
  query: string;
  device: string;
  page: number;
  pageSize: number;
  rule?: ExtensionRule;
}) {
  return http.request<PreviewResult>({
    url: '/webSearch/extension/preview',
    method: 'POST',
    params,
  });
}
