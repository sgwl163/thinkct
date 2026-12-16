import { http } from '@/utils/http/axios';

export interface SearchSite {
  id: number;
  name: string;
  startUrl: string;
  allowedHosts: string[];
  includePatterns?: string[];
  excludePatterns?: string[];
  status: number;
  maxPages: number;
  maxDepth: number;
  requestIntervalMs: number;
  lastCrawledAt?: string | null;
  lastError?: string;
}

export function List(params) {
  return http.request({ url: '/webSearch/site/list', method: 'get', params });
}

export function Edit(params) {
  return http.request({ url: '/webSearch/site/edit', method: 'POST', params });
}

export function Delete(params) {
  return http.request({ url: '/webSearch/site/delete', method: 'POST', params });
}

export function Crawl(params) {
  return http.request<{ jobId: number }>({ url: '/webSearch/site/crawl', method: 'POST', params });
}
export function AccessCheck(params) {
  return http.request({ url: '/webSearch/site/access-check', method: 'POST', params });
}
export function CleanupPreview(params) {
  return http.request({ url: '/webSearch/site/cleanup-preview', method: 'get', params });
}
export function CleanupApply(params) {
  return http.request<{ deleted: number; hasMore: boolean }>({
    url: '/webSearch/site/cleanup-apply',
    method: 'POST',
    params,
  });
}
