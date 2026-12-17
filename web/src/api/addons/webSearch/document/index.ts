import { http } from '@/utils/http/axios';

export interface SearchDocument {
  id: number;
  siteId: number;
  url: string;
  title: string;
  snippet: string;
  language: string;
  publishedAt?: string | null;
  fetchedAt?: string | null;
  status: number;
}

export interface DocumentDetail extends SearchDocument {
  content: string;
}

export type DocumentEditParams = Omit<DocumentDetail, 'id' | 'fetchedAt' | 'status'> &
  ({ id?: never; status: number } | { id: number; status?: never });

export interface DocumentListParams {
  page: number;
  pageSize: number;
  siteId?: number;
  keyword?: string;
  status?: number;
}

export interface DocumentListResult {
  page: number;
  pageSize: number;
  pageCount: number;
  totalCount: number;
  list: SearchDocument[];
}

export function List(params: DocumentListParams) {
  return http.request<DocumentListResult>({
    url: '/webSearch/document/list',
    method: 'get',
    params,
  });
}

export function View(params: { id: number }) {
  return http.request<DocumentDetail>({
    url: '/webSearch/document/view',
    method: 'get',
    params,
  });
}

export function Edit(params: DocumentEditParams) {
  return http.request(
    { url: '/webSearch/document/edit', method: 'POST', params },
    // The default formatter trims strings, including the document body.
    { formatDate: false }
  );
}

export function Delete(params: { id: number }) {
  return http.request({
    url: '/webSearch/document/delete',
    method: 'POST',
    params,
  });
}

export function Status(params: { id: number; status: number }) {
  return http.request({
    url: '/webSearch/document/status',
    method: 'POST',
    params,
  });
}
