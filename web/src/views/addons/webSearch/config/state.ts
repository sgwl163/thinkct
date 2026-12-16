import { ref } from 'vue';
import type { LegacySettingField, SettingValue, SettingGroup } from '@/api/addons/webSearch/config';

// Keep the full form draft while group query changes remount the page.
export const fields = ref<LegacySettingField[]>([]);
export const groups = ref<SettingGroup[]>([]);
export const values = ref<Record<string, SettingValue>>({});
