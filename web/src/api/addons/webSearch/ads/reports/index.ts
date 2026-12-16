import { requestAds, type ReportRow, type PageParams, type PageResult } from '../types';
export const List = (params: PageParams) =>
  requestAds<PageResult<ReportRow>>('reports/list', 'get', params);
