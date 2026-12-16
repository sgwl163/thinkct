import { requestAds, type Overview } from '../types';
export const List = () => requestAds<Overview>('overview/list', 'get');
