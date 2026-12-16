import { http } from '@/utils/http/axios';

export type AdSlot = 'top' | 'side' | 'both';
export type ApplicationStatus = 'new' | 'following' | 'converted' | 'closed';
export type CampaignStatus = 'draft' | 'pending' | 'approved' | 'rejected' | 'archived';
export type KeywordMode = 'exact' | 'phrase';

export interface PageParams {
  page: number;
  pageSize: number;
  keyword?: string;
  status?: string;
  advertiserId?: number;
  campaignId?: number;
  slot?: string;
  daily?: boolean;
  expiring?: boolean;
  days?: 1 | 7 | 30;
  ownerId?: number;
  from?: string;
  to?: string;
  version?: number;
  keywordId?: number;
}

export interface PageResult<T> extends PageParams {
  list: T[];
  totalCount: number;
  pageCount: number;
  collecting?: boolean;
}

export interface Overview {
  expiring: number;
  pending: number;
  reviewing: number;
  active: number;
  impressions: number;
  clicks: number;
  collecting: boolean;
}

export interface AdSettings {
  applyOpen: boolean;
  contact: string;
  deliveryOpen: boolean;
  topOpen: boolean;
  sideOpen: boolean;
  eventOpen: boolean;
  defaultIconPath: string;
}

export interface Application {
  id: number;
  brand: string;
  receipt?: string;
  website: string;
  slot: AdSlot;
  contact: string;
  status: ApplicationStatus;
  ownerId: number;
  createdAt: string;
  updatedAt: string;
  campaignId: number;
}

export interface ApplicationContact {
  contact: string;
  notes: string;
  keywords: string;
  followUp: string;
}

export interface Advertiser {
  id: number;
  brand: string;
  contactOwner: string;
  host: string;
  iconPath: string;
  official: boolean;
  officialStatus?: import('../official').OfficialStatus;
  officialExpiresAt?: string;
  status: number;
  version: number;
}

export interface CampaignKeyword {
  id?: number;
  text: string;
  negative: boolean;
  mode: KeywordMode;
  priority: number;
}

export interface Campaign {
  id: number;
  advertiserId: number;
  brand: string;
  slot: 'top' | 'side';
  title: string;
  description: string;
  url: string;
  imagePath: string;
  iconPath: string;
  priority: number;
  startAt: string;
  endAt: string;
  version: number;
  status: CampaignStatus;
  enabled: boolean;
  reason: string;
  reviewerId: number;
  reviewedAt: string;
  keywords: CampaignKeyword[];
}

export interface KeywordRow {
  id: number;
  campaignId: number;
  advertiserId: number;
  brand: string;
  title: string;
  slot: 'top' | 'side';
  version: number;
  status: CampaignStatus;
  text: string;
  negative: boolean;
  mode: KeywordMode;
  priority: number;
  hits: number;
  impressions: number;
  clicks: number;
  avgRank: number;
  firstCount: number;
  organicRank: number;
}

export interface ReportRow extends Omit<KeywordRow, 'id' | 'status' | 'priority'> {
  date: string;
  keywordId: number;
}

export interface AdPreview {
  matched: boolean;
  candidateCount?: number;
  keyword?: string;
  mode?: KeywordMode;
  keywordReason?: string;
  keywordPriority?: number;
  campaignPriority?: number;
  rank: number;
  reason: string;
  ad?: {
    brand: string;
    host: string;
    official: boolean;
    icon: string;
    image: string;
    title: string;
    description: string;
    url: string;
    slot: 'top' | 'side';
  };
}

export function requestAds<T>(name: string, method: 'get' | 'post', params?: object) {
  return http.request<T>({ url: `/webSearch/ads/${name}`, method, params });
}
