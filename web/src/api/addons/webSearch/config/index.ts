import { http } from '@/utils/http/axios';

export interface SettingOption {
  label: string;
  value: string;
}

export interface SettingField {
  key: string;
  name: string;
  type: 'text' | 'textarea' | 'number' | 'switch' | 'select';
  value: string | number | boolean;
  required?: boolean;
  tip?: string;
  options?: SettingOption[];
}

export interface LegacySettingField {
  key: string;
  label: string;
  group?: string;
  type: SettingField['type'];
  default: SettingField['value'];
  required?: boolean;
  help?: string;
  options?: SettingOption[];
}

export interface SettingGroup {
  key: string;
  name: string;
  tip?: string;
  fields: SettingField[];
}

export type SettingValue = string | number | boolean;

export interface AddonSettings {
  groups?: SettingGroup[];
  fields: LegacySettingField[];
  values: Record<string, SettingValue>;
}

export function getAddonSettings() {
  return http.request<AddonSettings>({ url: '/webSearch/config/list', method: 'GET' });
}

export function saveAddonSettings(values: Record<string, SettingValue>) {
  return http.request<void>({ url: '/webSearch/config/update', method: 'POST', params: { values } });
}
