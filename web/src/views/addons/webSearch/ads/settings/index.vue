<template>
  <n-card title="推广设置" class="proCard" :bordered="false">
    <n-empty v-if="!can('settings/list')" description="无查看权限" />
    <n-spin v-else :show="loading"
      ><n-result v-if="failed" status="error" title="读取设置失败"
        ><template #footer><n-button @click="load">重试</n-button></template></n-result
      >
      <n-form
        v-else-if="settings"
        :model="settings"
        :disabled="!editable || saving"
        label-placement="left"
        label-width="126"
        style="max-width: 680px"
      >
        <n-divider title-placement="left">合作咨询</n-divider>
        <n-form-item label="接受申请"><n-switch v-model:value="settings.applyOpen" /></n-form-item>
        <n-form-item label="公开商务联系"
          ><n-input
            v-model:value="settings.contact"
            maxlength="150"
            placeholder="此处内容对外公开，请使用商务邮箱或电话"
        /></n-form-item>
        <n-divider title-placement="left">搜索投放</n-divider>
        <n-form-item label="投放总开关"
          ><n-switch v-model:value="settings.deliveryOpen"
        /></n-form-item>
        <n-form-item label="顶部文字广告"
          ><n-switch v-model:value="settings.topOpen"
        /></n-form-item>
        <n-form-item label="桌面右栏广告"
          ><n-switch v-model:value="settings.sideOpen"
        /></n-form-item>
        <n-form-item label="默认图标"
          ><AssetInput v-model:value="settings.defaultIconPath" :readonly="!editable || saving"
        /></n-form-item>
        <n-form-item label="采集推广事件"
          ><n-switch v-model:value="settings.eventOpen"
        /></n-form-item>
        <n-alert type="info" class="mb-4"
          >采集还需要服务端配置统计密钥。实际状态请查看推广概览。关闭采集不会暂停已审核的广告。</n-alert
        >
        <n-space v-if="editable"
          ><n-button type="primary" :loading="saving" @click="confirmSave">保存设置</n-button
          ><n-button @click="load">撤销修改</n-button></n-space
        >
      </n-form></n-spin
    ></n-card
  >
</template>
<script lang="ts" setup>
  import { computed, onMounted, ref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import AssetInput from '../AssetInput.vue';
  import { List, Update } from '@/api/addons/webSearch/ads/settings';
  import type { AdSettings } from '@/api/addons/webSearch/ads/types';
  import { can, adImageSource } from '../model';
  const editable = computed(() => can('settings/update'));
  const settings = ref<AdSettings>(),
    loading = ref(false),
    saving = ref(false),
    failed = ref(false);
  const message = useMessage(),
    dialog = useDialog();
  async function load() {
    if (!can('settings/list') || saving.value || loading.value) return;
    loading.value = true;
    try {
      settings.value = await List();
      failed.value = false;
    } catch {
      failed.value = true;
    } finally {
      loading.value = false;
    }
  }
  function confirmSave() {
    if (!settings.value || !editable.value || saving.value || loading.value) return;
    const value = { ...settings.value, contact: settings.value.contact.trim() };
    if (value.defaultIconPath && !adImageSource(value.defaultIconPath))
      return message.error('图标地址无效');
    dialog.warning({
      title: '确认保存推广设置',
      content: `申请${value.applyOpen ? '开启' : '关闭'}，投放${value.deliveryOpen ? '开启' : '关闭'}。保存后将影响后续请求。`,
      positiveText: '确认保存',
      negativeText: '取消',
      onPositiveClick: async () => {
        if (saving.value || !editable.value) return;
        saving.value = true;
        try {
          await Update(value);
          message.success('设置已保存');
          settings.value = value;
        } catch {
          return false;
        } finally {
          saving.value = false;
        }
      },
    });
  }
  onMounted(load);
</script>
