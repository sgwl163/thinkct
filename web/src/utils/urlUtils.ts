import { RouteLocationRaw } from 'vue-router';
import router from '@/router';
import { PageEnum } from '@/enums/pageEnum';
import { isExcludedTabRoute, useTabsViewStore } from '@/store/modules/tabsView';

/**
 * 将对象添加当作参数拼接到URL上面
 * @param baseUrl 需要拼接的url
 * @param obj 参数对象
 * @returns {string} 拼接后的对象
 * 例子:
 *  let obj = {a: '3', b: '4'}
 *  setObjToUrlParams('www.baidu.com', obj)
 *  ==>www.baidu.com?a=3&b=4
 */
export function setObjToUrlParams(baseUrl: string, obj: object): string {
  let parameters = '';
  let url = '';
  for (const key in obj) {
    parameters += key + '=' + encodeURIComponent(obj[key]) + '&';
  }
  parameters = parameters.replace(/&$/, '');
  if (/\?$/.test(baseUrl)) {
    url = baseUrl + parameters;
  } else {
    url = baseUrl.replace(/\/?$/, '?') + parameters;
  }
  return url;
}

export function encodeParams(obj) {
  const arr = [];
  for (const p in obj) {
    // @ts-ignore
    arr.push(encodeURIComponent(p) + '=' + encodeURIComponent(obj[p]));
  }
  return arr.join('&');
}

/**
 * 获取文件后缀
 */
export function getFileExt(fileName: string) {
  if (fileName === undefined || fileName === '') {
    return ``;
  }
  return fileName.substring(fileName.lastIndexOf('.') + 1);
}

/**
 * 获取当访问的url，不含参数
 */
export function getNowUrl(): string {
  const w = window.location;
  return w.protocol + '//' + w.host + w.pathname;
}

export function parseImageList(value: string | string[] | null | undefined): string[] {
  let images: unknown = value;
  if (typeof value === 'string') {
    const raw = value.trim();
    images = raw.split(',');
    if (raw.startsWith('[')) {
      try {
        const parsed: unknown = JSON.parse(raw);
        if (Array.isArray(parsed)) images = parsed;
      } catch {
        // Older records can contain comma-separated URLs.
      }
    }
  }
  if (!Array.isArray(images)) return [];
  return images
    .filter((item): item is string => typeof item === 'string')
    .map((item) => item.trim())
    .filter(Boolean);
}

// Vue Router 会在本标签页的后台导航历史中保存上一页地址。
export function goBackOrToPage(to: RouteLocationRaw): void {
  const back = router.options.history.state.back;
  if (typeof back === 'string' && /^\/(?!\/)/.test(back)) {
    const previous = router.resolve(back);
    if (previous.path === PageEnum.BASE_HOME || !isExcludedTabRoute(previous)) {
      router.back();
      return;
    }
  }
  const fallback =
    typeof to === 'object' && 'name' in to && to.name && !router.hasRoute(to.name)
      ? PageEnum.BASE_HOME
      : to;
  void router.replace(fallback);
}

/** 校验登录回跳地址。query 已由路由解码，保留原始参数编码，避免二次解码。 */
export function getLoginRedirect(value: unknown): string {
  if (typeof value !== 'string' || !value.startsWith('/') || value.startsWith('//')) {
    return PageEnum.BASE_HOME;
  }

  try {
    const path = decodeURIComponent(value.split(/[?#]/)[0]);
    if (
      path.startsWith('//') ||
      /[\\\s]/.test(path) ||
      /[\u0000-\u001f\u007f]/.test(path + value) ||
      path.replace(/\/+$/, '').toLowerCase() === PageEnum.BASE_LOGIN
    ) {
      return PageEnum.BASE_HOME;
    }
  } catch {
    return PageEnum.BASE_HOME;
  }

  return value;
}

/** 更新当前页面查询参数，同时更新当前标签页，不增加后退记录。 */
export async function setRouteQuery(key: string, value: string | number) {
  const route = router.currentRoute.value;
  const target = {
    path: route.path,
    query: { ...route.query, [key]: String(value) },
    hash: route.hash,
  };
  const failure = await router.replace(target);
  if (!failure && router.currentRoute.value.fullPath === router.resolve(target).fullPath) {
    const { fullPath, hash, meta, name, params, path, query } = router.currentRoute.value;
    useTabsViewStore().replaceTabs(route.fullPath, {
      fullPath,
      hash,
      meta,
      name: name as string,
      params,
      path,
      query,
    });
  }
  return failure;
}
