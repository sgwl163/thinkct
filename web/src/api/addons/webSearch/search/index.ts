import { http } from '@/utils/http/axios';

export interface SearchPreviewRequest {
  query: string;
  page: number;
  pageSize: number;
  site?: string;
  period?: 'hour' | 'day' | 'week' | 'month' | 'year' | '';
}

export interface SearchPreviewResult {
  id: string;
  title: string;
  url: string;
  siteName: string;
  snippet: string;
  publishedAt?: string;
  imageUrl?: string;
}

export interface SearchPreviewResponse {
  query: string;
  highlightTerms?: string[];
  relatedSearches?: string[];
  recommendations?: SearchPreviewResult[];
  results: SearchPreviewResult[];
  total: number;
  page: number;
  pageSize: number;
  hasMore: boolean;
  responseTime: number;
}

export function SearchPreview(params: SearchPreviewRequest) {
  return http.request<SearchPreviewResponse>({
    url: '/webSearch/site/preview',
    method: 'POST',
    params,
  });
}
