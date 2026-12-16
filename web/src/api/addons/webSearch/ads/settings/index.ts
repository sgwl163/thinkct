import { requestAds, type AdSettings } from '../types';
export const List = () => requestAds<AdSettings>('settings/list', 'get');
export const Update = (params: AdSettings) => requestAds('settings/update', 'post', params);
