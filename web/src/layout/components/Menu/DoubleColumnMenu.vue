<template>
  <div class="double-column-menu">
    <!-- 统一的头部容器 -->
    <div class="menu-header" :class="[getMenuClass, { collapsed: _props.secondMenuCollapsed }]">
      <div class="header-content" :class="{ 'header-content--compact': isLongSiteName }">
        <!-- LOGO 区域 -->
        <div class="logo-area">
          <img src="~@/assets/images/logo.png" alt="logo" class="logo-img" />
        </div>
        <!-- 网站名称区域 -->
        <div v-if="!_props.secondMenuCollapsed" class="header-title">
          {{ userStore.loginConfig?.projectName }}
        </div>
      </div>
    </div>

    <!-- 菜单容器 -->
    <div class="menu-container">
      <!-- 一级菜单 -->
      <div class="first-level-menu" :class="getMenuClass">
        <div class="first-level-scroll">
          <div
            v-for="menu in firstLevelMenus"
            :key="menu.key"
            class="first-level-item"
            :class="{ active: activeFirstMenu === menu.key }"
            @click="selectFirstMenu(menu)"
          >
            <n-icon v-if="menu.icon" :component="menu.icon" :size="20" />
            <div class="menu-title">
              {{ menu.label }}
            </div>
          </div>
        </div>
      </div>

      <!-- 二级菜单 -->
      <div
        class="second-level-menu"
        :class="[getMenuClass, { collapsed: _props.secondMenuCollapsed }]"
      >
        <div class="second-level-content">
          <n-menu
            v-if="secondLevelMenus.length > 0"
            :options="secondLevelMenus"
            :inverted="inverted"
            :collapsed="_props.secondMenuCollapsed"
            :collapsed-width="50"
            :collapsed-icon-size="18"
            :dropdown-props="{ trigger: 'click' }"
            :render-icon="_props.secondMenuCollapsed ? renderCollapsedIcon : undefined"
            :value="selectedKeys"
            :expanded-keys="openKeys"
            @update:value="clickMenuItem"
            @update:expanded-keys="openKeys = $event"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed, watch, h } from 'vue';
  import type { MenuOption } from 'naive-ui';
  import { useRoute, useRouter } from 'vue-router';
  import { useAsyncRouteStore } from '@/store/modules/asyncRoute';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { useUserStore } from '@/store/modules/user';
  import { useDesignSettingStore } from '@/store/modules/designSetting';
  import { MenuOutlined } from '@vicons/antd';

  const _props = defineProps({
    secondMenuCollapsed: {
      type: Boolean,
      default: false,
    },
  });

  const emit = defineEmits(['clickMenuItem', 'update:secondMenuCollapsed']);
  const currentRoute = useRoute();
  const router = useRouter();
  const userStore = useUserStore();
  const asyncRouteStore = useAsyncRouteStore();
  const settingStore = useProjectSettingStore();
  const designStore = useDesignSettingStore();
  const activeFirstMenu = ref<string>('');
  const selectedKeys = ref<string>(currentRoute.name as string);
  const firstLevelMenus = computed(() => asyncRouteStore.visibleMenus);
  const secondLevelMenus = computed(
    () => firstLevelMenus.value.find((menu) => menu.key === activeFirstMenu.value)?.children || []
  );
  const openKeys = ref<string[]>([]);
  const inverted = computed(() => {
    return ['dark', 'header-dark'].includes(settingStore.navTheme);
  });

  const isLongSiteName = computed(() => (userStore.loginConfig?.projectName?.length ?? 0) > 10);

  // 菜单样式类
  const getMenuClass = computed(() => {
    const navTheme = settingStore.navTheme;
    return {
      dark: navTheme === 'dark' || navTheme === 'header-dark',
      light: navTheme === 'light',
    };
  });

  // 获取当前路由名称（考虑 activeMenu）
  const getCurrentRouteName = computed(() => {
    const activeMenu: string = (currentRoute.meta?.activeMenu as string) || '';
    return activeMenu || (currentRoute.name as string);
  });

  function selectFirstMenu(menu: any) {
    activeFirstMenu.value = menu.key;
    const first = menu.children?.[0];
    const child = first?.children?.[0];
    openKeys.value = child ? [first.key] : [];
    clickMenuItem(child?.key || first?.key || menu.key);
  }

  function renderCollapsedIcon(option: MenuOption) {
    return option.icon ? option.icon() : h(MenuOutlined, { 'aria-hidden': true });
  }

  function clickMenuItem(key: string) {
    if (/http(s)?:/.test(key)) {
      window.open(key);
    } else if (selectedKeys.value !== key) {
      router.push({ name: key });
    }
    selectedKeys.value = key;
    emit('clickMenuItem', key);
  }

  watch(
    [() => currentRoute.fullPath, firstLevelMenus],
    () => {
      const key = getCurrentRouteName.value;
      selectedKeys.value = key;
      const group = firstLevelMenus.value.find(
        (menu) =>
          menu.key === key ||
          menu.children?.some(
            (child) => child.key === key || child.children?.some((page) => page.key === key)
          )
      );
      activeFirstMenu.value =
        group?.key || activeFirstMenu.value || firstLevelMenus.value[0]?.key || '';
      const parent = secondLevelMenus.value.find(
        (child) => child.key !== key && child.children?.some((page) => page.key === key)
      );
      openKeys.value = parent ? [parent.key] : [];
    },
    { immediate: true }
  );
</script>

<style lang="less" scoped>
  .double-column-menu {
    display: flex;
    flex-direction: column;
    height: 100vh;

    .menu-header {
      height: 64px;
      width: 240px;
      display: flex;
      align-items: center;
      justify-content: center;
      background: #001428;
      flex-shrink: 0;
      transition: width 0.3s cubic-bezier(0.4, 0, 0.2, 1);
      overflow: hidden;
      position: relative;

      &::before {
        content: '';
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        height: 1px;
        background: linear-gradient(90deg, transparent, rgba(64, 158, 255, 0.3), transparent);
      }

      &.collapsed {
        width: 130px;
      }

      &.light {
        background: #fff;

        &::before {
          background: linear-gradient(90deg, transparent, rgba(64, 158, 255, 0.2), transparent);
        }
      }

      .header-content {
        display: flex;
        align-items: center;
        gap: 14px;
        max-width: 100%;
        padding: 0 18px;

        &--compact {
          gap: 8px;
          padding: 0 10px;
        }
      }

      .logo-area {
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        height: 100%;

        .logo-img {
          max-width: 32px;
          max-height: 32px;
          width: auto;
          height: auto;
          object-fit: contain;
          border-radius: 50%;
        }
      }

      .header-title {
        display: flex;
        align-items: center;
        font-size: 15px;
        font-weight: 700;
        letter-spacing: 0.3px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        line-height: 1.2;
        height: 100%;
        color: #ffffff;
      }
    }

    .light .header-title {
      color: #333639;
    }

    .menu-container {
      display: flex;
      flex: 1;
      overflow: hidden;
    }

    .first-level-menu {
      width: 80px;
      background: #001428;
      display: flex;
      flex-direction: column;
      flex-shrink: 0;
      height: 100%;
      border-right: 1px solid rgba(255, 255, 255, 0.08);

      &.light {
        background: #fff;
        border-right-color: #e5e7eb;

        .first-level-item {
          color: #4a5568;

          &:hover {
            background: rgba(64, 158, 255, 0.08);
            color: v-bind('designStore.appTheme');
          }

          &.active {
            font-weight: 600;
          }
        }
      }

      .first-level-scroll {
        flex: 1;
        overflow-y: auto;
        overflow-x: hidden;
        padding: 8px 5px;

        // 隐藏滚动条
        &::-webkit-scrollbar {
          width: 0;
          display: none;
        }

        -ms-overflow-style: none;
        scrollbar-width: none;
      }

      .first-level-item {
        width: 70px;
        height: 62px;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        color: rgba(255, 255, 255, 0.7);
        transition:
          background-color 0.3s,
          color 0.3s;
        border-radius: 8px;
        margin-bottom: 4px;

        &:hover {
          background: rgba(255, 255, 255, 0.08);
          color: #fff;
        }

        &.active {
          background: v-bind('designStore.appTheme');
          color: #fff;
          font-weight: 600;
        }

        .menu-title {
          font-size: 12px;
          margin-top: 5px;
          text-align: center;
          line-height: 1.3;
          max-width: 64px;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
      }
    }

    .second-level-menu {
      width: 160px;
      background: #001428;
      display: flex;
      flex-direction: column;
      flex-shrink: 0;
      height: 100%;
      transition: width 0.3s cubic-bezier(0.4, 0, 0.2, 1);

      &.light {
        background: #fff;
      }

      &.collapsed {
        width: 50px;

        :deep(.n-menu) {
          padding: 8px 0;

          .n-menu-item-content--child-active {
            background-color: var(--n-item-color-active);
          }
        }
      }

      .second-level-content {
        flex: 1;
        overflow-y: auto;
        overflow-x: hidden;

        &::-webkit-scrollbar {
          width: 0;
          display: none;
        }

        -ms-overflow-style: none;
        scrollbar-width: none;
      }

      &:not(.collapsed) :deep(.n-menu-item-content) {
        padding-left: 14px !important;
      }

      :deep(.n-menu) {
        background: transparent;
        padding: 10px 8px;

        .n-menu-item {
          margin-top: 4px;
          border-radius: 6px;
          height: 44px;
          font-size: 14px;
          transition: background-color 0.3s;

          &:hover {
            background: rgba(64, 158, 255, 0.1);
          }
        }

        .n-menu-item-content {
          border-radius: 6px;
          &::before {
            display: none !important;
          }
        }

        .n-menu-item-content.n-menu-item-content--selected::before {
          display: none !important;
        }

        .n-menu-item-content--selected {
          border-radius: 6px;
          transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
          background-color: var(--n-item-color-active) !important;
        }

        .n-menu-item--selected {
          background-color: transparent !important;

          .n-menu-item-content {
            background-color: v-bind('designStore.appTheme') !important;
            color: #ffffff !important;
            font-weight: 600 !important;

            &::before {
              display: none !important;
            }

            span,
            .n-menu-item-content__icon,
            * {
              color: #ffffff !important;
            }
          }
        }
      }

      &.light :deep(.n-menu) {
        .n-menu-item {
          &:hover {
            background: rgba(64, 158, 255, 0.06);
          }
        }
      }
    }
  }
</style>
