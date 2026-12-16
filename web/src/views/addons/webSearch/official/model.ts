import type { OfficialStatus, Method } from '@/api/addons/webSearch/official';

export const statuses: Record<OfficialStatus, string> = {
  none: '未认证',
  legacy: '旧核验待复核',
  pending: '待审核',
  approved: '已认证',
  rejected: '已驳回',
  revoked: '已撤销',
  expired: '已过期',
};
export const methods: Record<Method, string> = {
  registry: '登记信息',
  authorization: '授权证明',
  other: '其他',
};
export function validReference(value: string) {
  return (
    /^[\p{Script=Han}A-Za-z0-9._/-]{1,80}$/u.test(value) &&
    !value.includes('//') &&
    !value.includes('..') &&
    !/^www\./i.test(value) &&
    !/^(?:[\p{Script=Han}\w-]+\.)+(?:[a-z]{2,}|[\p{Script=Han}]{2,}|xn--[\w-]+)(?:\/|$)/iu.test(
      value
    ) &&
    !/^\d+(?:\.\d+){3}(?:\/|$)/.test(value)
  );
}
