import { computed } from 'vue';
import type { RouteLocationNormalized, RouteRecordRaw } from 'vue-router';
import { Router, START_LOCATION } from 'vue-router';
import type { generatorMenu } from '@/utils';
import { useUserStoreWidthOut } from '@/store/modules/user';
import { useAsyncRouteStoreWidthOut } from '@/store/modules/asyncRoute';
import { isExcludedTabRoute } from '@/store/modules/tabsView';
import { ACCESS_TOKEN } from '@/store/mutation-types';
import { storage } from '@/utils/Storage';
import { PageEnum } from '@/enums/pageEnum';
import { ResultEnum } from '@/enums/httpEnum';
import { ErrorPageRoute } from '@/router/base';
import { jump } from '@/utils/http/axios';
import { getNowUrl } from '@/utils/urlUtils';

const LOGIN_PATH = PageEnum.BASE_LOGIN;
const whitePathList = [LOGIN_PATH]; // no redirect whitelist

function resolveMenuPage(
  router: Router,
  target: RouteLocationNormalized,
  visited = new Set<string>()
): string | undefined {
  const record = target.matched.at(-1);
  if (!record || visited.has(record.path)) return;
  const redirect = record.meta.menuRedirect ?? record.redirect;
  if (!redirect) {
    return isExcludedTabRoute(target) ? undefined : target.fullPath;
  }

  const branch = new Set(visited).add(record.path);
  if (typeof redirect === 'string' && /^\/(?!\/)/.test(redirect)) {
    const destination = router.resolve(
      /[?#]/.test(redirect) ? redirect : { path: redirect, query: target.query, hash: target.hash },
      START_LOCATION
    );
    const path = resolveMenuPage(router, destination, branch);
    if (path) return path;
  }

  for (const child of record.children) {
    const candidate = resolveNamedMenu(router, child.name, target);
    if (!candidate) continue;
    const path = resolveMenuPage(router, candidate, branch);
    if (path) return path;
  }
}

function resolveNamedMenu(router: Router, name: unknown, from: RouteLocationNormalized) {
  if (typeof name !== 'string' || /https?:/i.test(name) || !router.hasRoute(name)) return;
  try {
    return router.resolve({ name, query: from.query, hash: from.hash }, from);
  } catch {
    // 必填路由参数缺失时，继续查找其他入口。
  }
}

function findHomePath(router: Router, menus: ReturnType<typeof generatorMenu>): string | undefined {
  for (const menu of menus) {
    if (menu.children?.length) {
      const childPath = findHomePath(router, menu.children);
      if (childPath) return childPath;
      continue;
    }

    const target = resolveNamedMenu(router, menu.key, START_LOCATION);
    if (!target) continue;
    const path = resolveMenuPage(router, target);
    if (path) return path;
  }
}

export function createRouterGuards(router: Router) {
  const userStore = useUserStoreWidthOut();
  const asyncRouteStore = useAsyncRouteStoreWidthOut();
  const homePath = computed(() => findHomePath(router, asyncRouteStore.visibleMenus));
  let errorDialogOpen = false;

  router.beforeEach(async (to, from) => {
    window['$loading']?.start();

    // Whitelist can be directly entered
    if (whitePathList.includes(to.path as PageEnum)) {
      await userStore.LoadLoginConfig();
      return true;
    }

    const token = storage.get(ACCESS_TOKEN);

    if (!token) {
      // You can access without permissions. You need to set the routing meta.ignoreAuth to true
      if (to.meta.ignoreAuth) {
        return true;
      }

      return {
        path: LOGIN_PATH,
        replace: true,
        query: { redirect: to.fullPath },
      };
    }

    if (asyncRouteStore.getIsDynamicAddedRoute) {
      if (to.path === PageEnum.BASE_HOME) {
        if (homePath.value) return homePath.value;
      } else if (to.matched.at(-1)?.meta.menuRedirect) {
        // 配置目标已失效时，按当前角色的子菜单顺序查找可打开的页面。
        return resolveMenuPage(router, to) || { path: PageEnum.BASE_HOME, replace: true };
      } else if (
        from.path === LOGIN_PATH &&
        to.matched.some((record) => record.name === ErrorPageRoute.name)
      ) {
        // 登录回跳目标无权限或已删除时，进入当前账号的默认主页。
        return { path: PageEnum.BASE_HOME, replace: true };
      }
      return true;
    }

    const userInfo = await userStore.GetInfo();
    await userStore.LoadLoginConfig();

    // 是否允许获取微信openid，保留查询参数和页面锚点。
    if (userStore.allowWxOpenId()) {
      const URI = getNowUrl() + '#' + to.fullPath;
      jump('/wechat/authorize', { type: 'openId', syncRedirect: URI });
      return false;
    }

    await userStore.GetConfig();
    const routes = await asyncRouteStore.generateRoutes(userInfo);

    // 动态添加可访问路由表
    routes.forEach((item) => {
      router.addRoute(item as unknown as RouteRecordRaw);
    });

    // 添加404
    if (!router.hasRoute(ErrorPageRoute.name!)) {
      router.addRoute(ErrorPageRoute as unknown as RouteRecordRaw);
    }

    asyncRouteStore.setDynamicAddedRoute(true);
    // 新增路由后重新匹配目标地址，保留查询参数和锚点。
    return { path: to.path, query: to.query, hash: to.hash, replace: true };
  });

  router.afterEach((to, _, failure) => {
    if (!failure) {
      document.title = (to.meta.title as string) || document.title;
    }
    window['$loading']?.finish();
  });

  router.onError((error, to) => {
    window['$loading']?.finish();
    console.error('页面路由加载失败。', error);
    const dialog = window['$dialog'];
    if (!dialog || errorDialogOpen || error?.code === ResultEnum.TIMEOUT) {
      return;
    }

    errorDialogOpen = true;
    const closeDialog = () => {
      errorDialogOpen = false;
    };
    dialog.warning({
      title: '页面加载失败',
      content: '页面、用户信息或菜单加载失败，请检查网络后重试；若仍然失败，请联系管理员。',
      positiveText: '重试',
      negativeText: '取消',
      onPositiveClick: async () => {
        try {
          await router.replace(to.fullPath);
          return true;
        } catch {
          // 保留当前对话框，网络恢复后可继续重试，避免叠加提示。
          return false;
        }
      },
      onAfterLeave: closeDialog,
    });
  });
}
