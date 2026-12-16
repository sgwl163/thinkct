import { http } from '@/utils/http/axios';

interface KeywordCount {
  keyword: string;
  count: number;
}

export interface SearchQuality {
  enabled: boolean;
  searches: number;
  empty: number;
  eligible: number;
  clicked: number;
  organicClicks: number;
  recommendationClicks: number;
  averageMs: number;
  hot: KeywordCount[];
  noResults: KeywordCount[];
}

export function getQuality(days: number) {
  return http.request<SearchQuality>({
    url: '/webSearch/quality/list',
    method: 'get',
    params: { days },
  });
}
