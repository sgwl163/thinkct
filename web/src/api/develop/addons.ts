import { http } from '@/utils/http/axios';

export function List(params) {
  return http.request({
    url: '/addons/list',
    method: 'get',
    params,
  });
}

export type SettingValue = string | number | boolean;

export interface SettingField {
  key: string;
  name: string;
  type: 'text' | 'textarea' | 'number' | 'switch' | 'select';
  value: SettingValue;
  required?: boolean;
  tip?: string;
  options?: { label: string; value: string }[];
}

export interface LegacySettingField {
  key: string;
  label: string;
  group?: string;
  type: SettingField['type'];
  default: SettingValue;
  required?: boolean;
  help?: string;
  options?: { label: string; value: string }[];
}

export interface SettingGroup {
  key: string;
  name: string;
  tip?: string;
  fields: SettingField[];
}

interface AddonSettings {
  name: string;
  groups?: SettingGroup[];
  fields: LegacySettingField[];
  values: Record<string, SettingValue>;
}

export function Settings(name: string) {
  return http.request<AddonSettings>({ url: '/addons/settings', method: 'get', params: { name } });
}

export function SaveSettings(params: Pick<AddonSettings, 'name' | 'values'>) {
  return http.request({ url: '/addons/saveSettings', method: 'post', params });
}

export function Build(params) {
  return http.request({
    url: '/addons/build',
    method: 'post',
    params,
  });
}

export function Install(params: { name: string }) {
  return http.request({
    url: '/addons/install',
    method: 'post',
    params,
  });
}

export function Upgrade(params) {
  return http.request({
    url: '/addons/upgrade',
    method: 'post',
    params,
  });
}

export function UnInstall(params) {
  return http.request({
    url: '/addons/uninstall',
    method: 'post',
    params,
  });
}

export interface RemovalFile {
  path: string;
}

interface RemovalPlan {
  digest: string;
  items: string[];
  files?: RemovalFile[];
}

interface RemovalInput {
  name: string;
  digest: string;
  confirmed: boolean;
}

export function Purge(params: RemovalInput) {
  return http.request<RemovalPlan>({
    url: '/addons/purge',
    method: 'post',
    params,
    timeout: 120000,
  });
}

export function Delete(params: RemovalInput) {
  return http.request<RemovalPlan>({
    url: '/addons/delete',
    method: 'post',
    params,
    timeout: 120000,
  });
}

export interface UploadedAddon {
  name: string;
  version: string;
  scope: string;
  pendingBuild?: boolean;
}

export function UploadZip(file: File) {
  const data = new FormData();
  data.append('file', file);
  return http.request<UploadedAddon>({
    url: '/addons/uploadZip',
    method: 'post',
    params: data,
    timeout: 120000,
    headers: { 'Content-Type': 'multipart/form-data' },
  });
}

export async function PackSource({ name }: { name: string }) {
  const blob = await http.request<Blob>(
    {
      url: '/addons/packSource',
      method: 'post',
      params: { name },
      responseType: 'blob',
      timeout: 120000,
    },
    { isTransformResponse: false }
  );
  if ((await blob.slice(0, 4).text()) !== 'PK\x03\x04') {
    const error = await blob.slice(0, 4096).text();
    let reason = '插件源码打包失败';
    try {
      const result = JSON.parse(error);
      reason = result.message || result.msg || reason;
    } catch {
      /* 非 JSON 响应 */
    }
    throw new Error(reason);
  }
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = `${name}-source.zip`;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 30000);
}
