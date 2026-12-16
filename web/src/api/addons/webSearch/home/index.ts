import { http } from '@/utils/http/axios';

export interface HomeInfo {
  name: string;
  label: string;
  version: string;
  author: string;
  brief: string;
  displayTitle: string;
  welcomeMessage: string;
  showWelcome: boolean;
  showPluginInfo: boolean;
  showRefreshButton: boolean;
  welcomeType: 'info' | 'success' | 'warning';
  refreshButtonText: string;
  footerText: string;
}

export function getHomeInfo() {
  return http.request<HomeInfo>({ url: '/webSearch/home/list', method: 'GET' });
}
