import { groupSearchAds } from './search-ads';
import { adminMenus } from '@/api/system/menu';
import { constantRouterIcon } from './router-icons';
import { RouteRecordRaw } from 'vue-router';
import { Layout, ParentLayout } from '@/router/constant';
import type { AppRouteRecordRaw } from '@/router/types';

const Iframe = () => import('@/views/iframe/index.vue');
const LayoutMap = new Map<string, () => Promise<typeof import('*.vue')>>();

LayoutMap.set('LAYOUT', Layout);
LayoutMap.set('IFRAME', Iframe);

/** 规范化内部路由路径，保留查询参数、锚点和外链地址。 */
function normalizeRoutePath(path: string): string {
  if (/^https?:\/\//i.test(path)) return path;
  const suffixIndex = path.search(/[?#]/);
  const pathname = suffixIndex === -1 ? path : path.slice(0, suffixIndex);
  const suffix = suffixIndex === -1 ? '' : path.slice(suffixIndex);
  return (pathname.replace(/\/+/g, '/').replace(/\/$/, '') || '/') + suffix;
}

/**
 * 格式化 后端 结构信息并递归生成层级路由表
 * @param routerMap
 * @param parent
 * @returns {*}
 */
export const routerGenerator = (routerMap, parent?): any[] => {
  return routerMap.map((item) => {
    const path = normalizeRoutePath(`${(parent && parent.path) || ''}/${item.path}`);
    const currentRouter: any = {
      // 子菜单沿用后端的层级拼接规则，统一清理重复斜杠。
      path,
      // 路由名称，建议唯一
      name: item.name || '',
      // 该路由对应页面的 组件
      component: item.component,
      // meta: 页面标题, 菜单图标, 页面权限(供指令权限用，可去掉)
      meta: {
        ...item.meta,
        label: item.meta.title,
        icon: constantRouterIcon[item.meta.icon] || null,
        permissions: item.meta.permissions || null,
      },
    };

    // 权限路由注册后再判断目录的跳转目标。
    if (item.meta.type === 1 && (item.redirect || item.children?.length)) {
      currentRouter.meta.menuRedirect = item.redirect ? normalizeRoutePath(item.redirect) : true;
    }
    if (item.children?.length) {
      currentRouter.children = routerGenerator(item.children, currentRouter);
    }

    return currentRouter;
  });
};

/**
 * 动态生成菜单
 */
export async function generatorDynamicRouter(): Promise<RouteRecordRaw[]> {
  const result = await adminMenus();
  const routeList = routerGenerator(groupSearchAds(result?.list ?? []));
  return asyncImportRoute(routeList) as RouteRecordRaw[];
}

/**
 * 查找views中对应的组件文件
 * */
const currentViewModules = import.meta.glob('../views/**/*.{vue,tsx}');
// 保留映射对象引用，让既有路由调用方在热更新后也能找到新生成的页面。
const viewsModules: Record<string, () => Promise<Recordable>> =
  import.meta.hot?.data.viewsModules || {};
for (const key of Object.keys(viewsModules)) delete viewsModules[key];
Object.assign(viewsModules, currentViewModules);
if (import.meta.hot) {
  import.meta.hot.data.viewsModules = viewsModules;
  // 新增或删除页面只更新组件映射，避免生成期间反复刷新整页并中断请求。
  import.meta.hot.accept();
}
function asyncImportRoute(routes: AppRouteRecordRaw[], nested = false): AppRouteRecordRaw[] {
  return routes.filter((item) => {
    if (/^https?:\/\//i.test(item.name) && !item.children?.length) return true;

    if (item.children?.length) {
      item.children = asyncImportRoute(item.children, true);
      if (!item.children.length) delete item.children;
    }
    const component = item.component || (item.meta?.frameSrc ? 'IFRAME' : '');
    if (typeof component === 'string' && component) {
      item.component = LayoutMap.get(component) ?? dynamicImport(viewsModules, component);
    }

    if (item.component) return true;
    const hasLayoutFallback = item.children?.length || (!component && item.meta.menuRedirect);
    if (component || !hasLayoutFallback) {
      console.warn('菜单组件无法加载', {
        name: item.name,
        path: item.path,
        component,
      });
    }
    if (!hasLayoutFallback) return false;

    // 目录组件失效时，保留可用的子页面。
    item.component = nested ? ParentLayout : Layout;
    return true;
  });
}

function dynamicImport(modules: typeof viewsModules, component: string) {
  const base = `../views${component}`;
  const vue = modules[`${base}.vue`];
  const tsx = modules[`${base}.tsx`];
  if (vue && tsx) {
    console.warn('菜单组件路径同时匹配 Vue 和 TSX 文件', component);
    return;
  }
  return vue ?? tsx;
}
