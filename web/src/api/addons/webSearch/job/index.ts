import { http } from '@/utils/http/axios';

export interface CrawlJob {
  id: number;
  siteId: number;
  status: string;
  processedCount: number;
  indexedCount: number;
  failedCount: number;
  lastError: string;
  createdAt?: string | null;
  finishedAt?: string | null;
}

export interface PageParams {
  page: number;
  pageSize: number;
}

interface PageResult<T> extends PageParams {
  list: T[];
  pageCount: number;
  totalCount: number;
}

interface JobScope {
  siteId?: number;
  jobId?: number;
}

type ListParams = PageParams & JobScope;

export type ImageBucket =
  'scope' | 'robots' | 'quality' | 'limit' | 'directive' | 'duplicates' | 'policyError';

export interface ImageStatsSnapshot {
  candidates: number;
  inserted: number;
  duplicates: number;
  filtered: number;
  scopeFiltered: number;
  robotsFiltered: number;
  qualityFiltered: number;
  limitFiltered: number;
  directiveFiltered: number;
}

export interface ImageStatsSummary extends ImageStatsSnapshot {
  processedPages: number;
  policyErrorPages: number;
  policyRetryPages: number;
  coveragePages: number;
  coverageComplete: boolean;
}

interface ImageStatsResult {
  selection: { jobId: number; siteId: number; status: string } | null;
  summary: ImageStatsSummary | null;
  updatedAt: string | null;
}

export function ImageStats(params: JobScope, signal?: AbortSignal) {
  return http.request<ImageStatsResult>(
    { url: '/webSearch/job/image-stats', method: 'get', params, signal },
    { isShowErrorMessage: false }
  );
}

export function List(params: ListParams) {
  return http.request<PageResult<CrawlJob>>({ url: '/webSearch/job/list', method: 'get', params });
}

export function Retry(params: { id: number }) {
  return http.request<{ jobId: number }>({ url: '/webSearch/job/retry', method: 'POST', params });
}

export interface FrontierRow {
  id: number;
  jobId: number;
  siteId: number;
  url: string;
  status: number;
  attempts: number;
  lastError: string;
  title?: string;
  imageStats?: ImageStatsSnapshot | null;
  imagePolicyError?: boolean;
}

export interface CrawlRecord extends FrontierRow {
  siteName: string;
  siteStatus: number;
  jobStatus: string;
  depth: number;
  createdAt: string | null;
  updatedAt: string | null;
}

export interface URLDetailResult {
  record: CrawlRecord;
  document: {
    id: number;
    url: string;
    title: string;
    snippet: string;
    language: string;
    publishedAt: string | null;
    fetchedAt: string | null;
    content: string;
    imageUrl: string;
  } | null;
  history: PageResult<CrawlRecord>;
}

export interface FrontierStats {
  siteId: number;
  pending: number;
  leased: number;
  done: number;
  excluded: number;
  retry: number;
  failed: number;
}

export function URLs(params: ListParams & { imageBucket?: ImageBucket }) {
  return http.request<PageResult<FrontierRow>>({
    url: '/webSearch/job/urls',
    method: 'get',
    params,
  });
}

export function FailedURLs(params: ListParams) {
  return http.request<PageResult<FrontierRow>>({
    url: '/webSearch/job/failed-urls',
    method: 'get',
    params,
  });
}

export function URLDetail(params: PageParams & { id: number }) {
  return http.request<URLDetailResult>(
    { url: '/webSearch/job/url-detail', method: 'get', params },
    { isShowErrorMessage: false }
  );
}

export function RetryURL(params: { id: number }) {
  return http.request<{ jobId: number }>({
    url: '/webSearch/job/retry-url',
    method: 'POST',
    params,
  });
}

export function Stats(params: { siteId?: number }) {
  return http.request<{ list: FrontierStats[] }>({
    url: '/webSearch/job/stats',
    method: 'get',
    params,
  });
}
