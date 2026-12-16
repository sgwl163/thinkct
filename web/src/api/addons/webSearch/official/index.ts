import { http } from '@/utils/http/axios';

export type RecordStatus = 'pending' | 'approved' | 'rejected' | 'revoked' | 'expired';
export type OfficialStatus = RecordStatus | 'none' | 'legacy';
export type Method = 'registry' | 'authorization' | 'other';
export interface Filters {
  status?: RecordStatus | 'owners' | 'legacy' | 'expiring';
  keyword?: string;
  advertiserId?: number;
}
interface Page {
  page: number;
  pageSize: number;
}
export interface Owner {
  id: number;
  advertiserId: number;
  ownerVersion: number;
  brand: string;
  host: string;
  status: OfficialStatus;
}
export interface Certification extends Owner {
  status: RecordStatus;
  version: number;
  createdAt: string;
  expiresAt?: string;
  applicantId: number;
  reviewerId?: number;
  reviewedAt?: string;
  revokedAt?: string;
  revokerId?: number;
  parentId?: number;
}
export interface Detail extends Certification {
  method: Method;
  reference: string;
  reason?: string;
}
export interface Result extends Page {
  list: (Owner | Certification)[];
  totalCount: number;
  pageCount: number;
}
type Application = Pick<Detail, 'advertiserId' | 'ownerVersion' | 'method' | 'reference'>;
type Submission = Application & { expiresAt: string };
type Target = Pick<Certification, 'id' | 'version' | 'advertiserId'>;
const prefix = '/webSearch/official/';
export const List = (params: Page & Filters) =>
  http.request<Result>({ url: prefix + 'list', method: 'get', params });
export const View = (id: number) =>
  http.request<Detail>({ url: prefix + 'view', method: 'get', params: { id } });
export const Submit = (params: Submission) =>
  http.request({ url: prefix + 'submit', method: 'post', params });
export const Renew = (params: Target & Submission) =>
  http.request({ url: prefix + 'renew', method: 'post', params });
export const Approve = (params: Target & { expiresAt: string }) =>
  http.request({ url: prefix + 'approve', method: 'post', params });
export const Reject = (params: Target & { reason: string }) =>
  http.request({ url: prefix + 'reject', method: 'post', params });
export const Revoke = (params: Target & { reason: string }) =>
  http.request({ url: prefix + 'revoke', method: 'post', params });
