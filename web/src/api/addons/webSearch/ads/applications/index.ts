import {
  requestAds,
  type Application,
  type PageParams,
  type PageResult,
  type ApplicationContact,
} from '../types';
export const List = (params: PageParams) =>
  requestAds<PageResult<Application>>('applications/list', 'get', params);
export const View = (id: number) => requestAds<Application>('applications/view', 'get', { id });
export const Contact = (id: number) =>
  requestAds<ApplicationContact>('applications/contact', 'get', { id });
export type Operation = 'claim' | 'follow' | 'close' | 'convert' | 'clear';
export const Process = (
  op: Operation,
  params: { id: number; ownerId?: number; note?: string; advertiserId?: number }
) => requestAds<{ campaignId?: number }>(`applications/${op}`, 'post', params);
