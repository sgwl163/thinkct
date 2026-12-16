import { requestAds, type Advertiser, type PageParams, type PageResult } from '../types';
export const List = (params: PageParams) =>
  requestAds<PageResult<Advertiser>>('advertisers/list', 'get', params);
export const View = (id: number) => requestAds<Advertiser>('advertisers/view', 'get', { id });
export type AdvertiserEdit = Pick<
  Advertiser,
  'id' | 'brand' | 'host' | 'contactOwner' | 'iconPath' | 'status' | 'version'
>;
export function Edit({ id, brand, host, contactOwner, iconPath, status, version }: AdvertiserEdit) {
  return requestAds('advertisers/edit', 'post', {
    id,
    brand,
    host,
    contactOwner,
    iconPath,
    status: String(status),
    version,
  });
}
export const Status = (params: Pick<Advertiser, 'id' | 'version' | 'status'>) =>
  requestAds('advertisers/status', 'post', { ...params, status: String(params.status) });
