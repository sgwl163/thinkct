import { computed, h } from 'vue';
import { useRouter } from 'vue-router';
import { TableAction } from '@/components/Table';
import { useDictStore } from '@/store/modules/dict';
import { usePermission } from '@/hooks/web/usePermission';
import type { ReportRow } from '@/api/addons/webSearch/ads/types';

export const dictionaries = {
  application: 'WebSearchAdApplicationStatus',
  campaign: 'WebSearchAdCampaignStatus',
  slot: 'WebSearchAdSlot',
  mode: 'WebSearchAdKeywordMode',
  enabled: 'sys_normal_disable',
};
export function loadOptions() {
  const dict = useDictStore();
  dict.loadOptions(Object.values(dictionaries));
  return dict;
}
export function label(type: keyof typeof dictionaries, value: string | number) {
  return useDictStore().getLabel(dictionaries[type], value) || String(value ?? '—');
}
export function options(type: keyof typeof dictionaries, both = false) {
  const dict = useDictStore();
  return computed(() =>
    dict.getOptionUnRef(dictionaries[type]).filter((o) => both || o.value !== 'both')
  );
}
export function permission(operation: string) {
  return `/webSearch/ads/${operation}`;
}
export function can(operation: string) {
  return usePermission().hasPermission([permission(operation)]);
}
export function useNavigation() {
  const router = useRouter();
  return (page: string, query: Record<string, string | number>) => {
    const name = `addons_webSearch_ads/${page}`;
    if (can(`${page}/list`) && router.hasRoute(name)) return router.push({ name, query });
  };
}
export type Action = [string, string, () => unknown, boolean?];
export function actions<T>(items: (row: T) => Action[]) {
  return {
    title: '操作',
    key: 'action',
    fixed: 'right',
    width: 225,
    render(row: T) {
      const available = items(row)
        .filter(([, op, , show]) => show !== false && can(op))
        .map(([label, op, run], i) => ({
          label,
          key: String(i),
          auth: [permission(op)],
          onClick: () => can(op) && run(),
        }));
      return available.length
        ? h(TableAction as any, {
            actions: available.slice(0, 2),
            dropDownActions: available
              .slice(2)
              .map(({ label, key, auth }) => ({ label, key, auth })),
            select: (key: string) => available[Number(key)]?.onClick(),
          })
        : '—';
    },
  };
}
export function col(title: string, key: string, width = 120) {
  return { title, key, width, ellipsis: { tooltip: true } };
}
export function dictCol(title: string, key: string, type: keyof typeof dictionaries) {
  return { ...col(title, key), render: (row) => label(type, row[key]) };
}
export function rate(n: number, d: number) {
  return d ? `${((n * 100) / d).toFixed(2)}%` : '—';
}
const details = [
  col('广告主', 'brand'),
  col('广告主 ID', 'advertiserId'),
  col('计划 ID', 'campaignId'),
  col('计划', 'title', 180),
  col('版本', 'version', 80),
  dictCol('广告位', 'slot', 'slot'),
  {
    ...col('匹配', 'mode'),
    render: (r: ReportRow) => `${r.negative ? '否定 · ' : ''}${label('mode', r.mode)}`,
  },
];
export const dailyMetrics = [
  '命中',
  '有效曝光',
  '点击',
  '点击率',
  '候选均位',
  '首位次数',
  '首位率',
  '自然首页均位',
].map((title, i) => ({
  ...col(
    title,
    ['hits', 'impressions', 'clicks', 'ctr', 'avgRank', 'firstCount', 'firstRate', 'organicRank'][
      i
    ],
    i === 7 ? 145 : 110
  ),
  align: 'right' as const,
  render: (r: ReportRow) =>
    [
      r.hits,
      r.impressions,
      r.clicks,
      rate(r.clicks, r.impressions),
      r.hits && r.avgRank ? Number(r.avgRank).toFixed(2) : '—',
      r.firstCount,
      rate(r.firstCount, r.hits),
      r.organicRank ? Number(r.organicRank).toFixed(2) : '未出现',
    ][i],
}));
export const metrics = [...details, ...dailyMetrics];
export function localImage(path: string) {
  return (
    typeof path === 'string' &&
    !path.includes('..') &&
    /^(?:[\w.-]+\/)+[\w.-]+\.(?:png|jpe?g|webp)$/i.test(path)
  );
}
export function adImageSource(value: string) {
  return localImage(value) || /^(?:https?:)?\/\/[^/\s]+\/\S+$/i.test(value);
}
export function mediaUrl(path: string) {
  return /^\/api\/webSearch\/ads\/media\/[1-9]\d*$/.test(path) ||
    /^(?:https?:)?\/\/[^/\s]+\/\S+$/i.test(path)
    ? path
    : '';
}
