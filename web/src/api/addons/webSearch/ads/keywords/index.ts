import {
  requestAds,
  type KeywordRow,
  type PageParams,
  type PageResult,
  type CampaignKeyword,
} from '../types';
export const List = (params: PageParams) =>
  requestAds<PageResult<KeywordRow>>('keywords/list', 'get', params);
export const Edit = (params: CampaignKeyword & { campaignId: number; version: number }) =>
  requestAds<{ id: number; version: number }>('keywords/edit', 'post', params);
export const Append = (params: {
  campaignId: number;
  version: number;
  keywords: CampaignKeyword[];
}) => requestAds<{ id: number; version: number }>('keywords/edit', 'post', params);
export const Delete = (params: { ids: number[]; campaignId: number; version: number }) =>
  requestAds<{ id: number; version: number }>('keywords/delete', 'post', params);
