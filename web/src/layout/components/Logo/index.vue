<template>
  <div class="logo">
    <img src="~@/assets/images/logo.png" alt="" :class="{ 'mr-2': !collapsed }" />
    <h2 v-show="!collapsed" class="title">{{ projectName }}</h2>
  </div>
</template>

<script>
  import { useUserStore } from '@/store/modules/user';

  export default {
    name: 'Index',
    props: {
      collapsed: {
        type: Boolean,
      },
    },
    setup() {
      const userStore = useUserStore();
      const projectName = userStore.loginConfig?.projectName;
      return {
        projectName,
      };
    },
  };
</script>

<style lang="less" scoped>
  .logo {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 64px;
    line-height: 64px;
    overflow: hidden;
    white-space: nowrap;
    // 新增样式
    font-size: 16px;
    font-weight: 700;
    line-height: normal;
    transition: 0.5s;

    img {
      width: auto;
      height: 32px;
      border-radius: 2px;
    }

    .title {
      margin-bottom: 0px;
    }
  }
</style>
