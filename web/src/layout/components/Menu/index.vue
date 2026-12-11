<template>
  <NMenu
    :options="menus"
    :inverted="inverted"
    :mode="mode"
    :collapsed="collapsed"
    :collapsed-width="64"
    :collapsed-icon-size="20"
    :indent="24"
    :expanded-keys="openKeys"
    :value="getSelectedKeys"
    @update:value="clickMenuItem"
    @update:expanded-keys="menuExpanded"
  />
</template>

<script lang="ts">
  import { defineComponent, ref, computed, watch } from 'vue';
  import { useRoute, useRouter } from 'vue-router';
  import { useAsyncRouteStore } from '@/store/modules/asyncRoute';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { useProjectSetting } from '@/hooks/setting/useProjectSetting';

  export default defineComponent({
    name: 'NavigationMenu',
    props: {
      mode: {
        // 菜单模式
        type: String,
        default: 'vertical',
      },
      collapsed: {
        // 侧边栏菜单是否收起
        type: Boolean,
      },
      //位置
      location: {
        type: String,
        default: 'left',
      },
    },
    emits: ['update:collapsed', 'clickMenuItem'],
    setup(props, { emit }) {
      // 当前路由
      const currentRoute = useRoute();
      const router = useRouter();
      const asyncRouteStore = useAsyncRouteStore();
      const settingStore = useProjectSettingStore();
      const { getNavMode } = useProjectSetting();
      const inverted = computed(() => ['dark', 'header-dark'].includes(settingStore.navTheme));
      const useSplitMenu = computed(
        () =>
          props.location !== 'drawer' &&
          getNavMode.value === 'horizontal-mix' &&
          settingStore.menuSetting.mixMenu
      );
      const rootName = computed(() => currentRoute.matched[0]?.name);
      const menus = computed(() => {
        const visible = asyncRouteStore.visibleMenus;
        if (!useSplitMenu.value) return visible;
        if (props.location === 'header')
          return visible.map((menu) => ({ ...menu, children: undefined }));
        return visible.filter((menu) => menu.key === rootName.value);
      });
      const getSelectedKeys = computed(() => {
        if (props.location !== 'header' || getNavMode.value === 'horizontal') {
          return (currentRoute.meta.activeMenu || currentRoute.name) as string;
        }
        return useSplitMenu.value
          ? ((currentRoute.matched[0]?.meta.activeMenu || rootName.value) as string) || ''
          : '';
      });
      const openKeys = ref<string[]>([]);
      watch(
        () => currentRoute.fullPath,
        () => {
          openKeys.value = currentRoute.matched.map((item) => item.name as string);
        },
        { immediate: true }
      );
      watch(useSplitMenu, () => {
        if (props.collapsed) emit('update:collapsed', false);
      });

      // 点击菜单
      function clickMenuItem(key: string) {
        if (/http(s)?:/.test(key)) {
          window.open(key);
        } else if (getSelectedKeys.value !== key) {
          router.push({ name: key });
        }
        emit('clickMenuItem' as any, key);
      }

      //展开菜单
      function menuExpanded(keys: string[]) {
        const latest = keys.find((key) => !openKeys.value.includes(key));
        openKeys.value =
          latest && menus.value.some((menu) => menu.key === latest && menu.children?.length)
            ? [latest]
            : keys;
      }

      return {
        openKeys,
        inverted,
        menus,
        getSelectedKeys,
        clickMenuItem,
        menuExpanded,
      };
    },
  });
</script>
