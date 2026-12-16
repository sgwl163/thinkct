import {
  requestAds,
  type Campaign,
  type PageParams,
  type PageResult,
  type AdPreview,
} from '../types';
export const List = (params: PageParams) =>
  requestAds<PageResult<Campaign>>('campaigns/list', 'get', params);
export const View = (id: number) => requestAds<Campaign>('campaigns/view', 'get', { id });
export const Edit = (
  params: Omit<Campaign, 'brand' | 'enabled' | 'reason' | 'reviewerId' | 'reviewedAt' | 'status'>
) => requestAds<{ id: number; version: number }>('campaigns/edit', 'post', params);
export type Operation = 'copy' | 'submit' | 'approve' | 'reject' | 'pause' | 'resume' | 'archive';
export const Process = (op: Operation, params: { id: number; version: number; reason?: string }) =>
  requestAds<{ id?: number; version?: number }>(`campaigns/${op}`, 'post', params);
export const Preview = (
  op: 'preview' | 'explain',
  params: { id: number; query: string; viewport: 'desktop' | 'mobile' }
) => requestAds<AdPreview>(`campaigns/${op}`, 'get', params);
