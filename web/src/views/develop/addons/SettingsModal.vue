<template>
  <n-modal
    show
    preset="card"
    class="addon-settings"
    :title="`插件配置 · ${name}`"
    :mask-closable="false"
    :closable="!saving"
    :close-on-esc="!saving"
    @update:show="emit('close')"
  >
    <n-spin :show="loading">
      <n-form :disabled="!canSave || saving" class="settings-fields" @submit.prevent>
        <n-form-item
          v-for="field in fields"
          :key="field.key"
          :label="field.label"
          :required="field.required"
        >
          <n-switch v-if="field.type === 'switch'" v-model:value="values[field.key] as boolean" />
          <n-input-number
            v-else-if="field.type === 'number'"
            v-model:value="values[field.key] as number"
            :precision="0"
          />
          <n-select
            v-else-if="field.type === 'select'"
            v-model:value="values[field.key] as string"
            :options="field.options"
          />
          <n-input v-else v-model:value="values[field.key] as string" :type="field.type" />
          <template v-if="field.help" #feedback>{{ field.help }}</template>
        </n-form-item>
        <n-empty v-if="!loading && !fields.length" description="暂无配置项" />
      </n-form>
    </n-spin>
    <template #footer>
      <n-space justify="end">
        <n-button :disabled="saving" @click="emit('close')">关闭</n-button>
        <n-button
          v-if="canSave"
          type="primary"
          :disabled="!fields.length"
          :loading="saving"
          @click="save"
          >保存</n-button
        >
      </n-space>
    </template>
  </n-modal>
</template>

<script setup lang="ts">
  import { onMounted, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import {
    Settings,
    SaveSettings,
    type SettingField,
    type SettingValue,
  } from '@/api/develop/addons';

  const props = defineProps<{ name: string; canSave: boolean }>();
  const emit = defineEmits(['close', 'refresh']);
  const message = useMessage();
  const loading = ref(true);
  const saving = ref(false);
  const fields = ref<SettingField[]>([]);
  const values = ref<Record<string, SettingValue>>({});

  onMounted(async () => {
    try {
      const data = await Settings(props.name);
      fields.value = data.fields ?? [];
      values.value = Object.fromEntries(
        fields.value.map((field) => [field.key, data.values?.[field.key] ?? field.default])
      );
    } catch {
      emit('refresh');
      emit('close');
    } finally {
      loading.value = false;
    }
  });

  async function save() {
    if (!props.canSave || saving.value || !fields.value.length) return;
    for (const field of fields.value) {
      const value = values.value[field.key];
      if (field.required && (value == null || (typeof value === 'string' && !value.trim()))) {
        message.warning(`请填写${field.label}`);
        return;
      }
      if (field.type === 'number' && !Number.isSafeInteger(value)) {
        message.warning(`${field.label}必须为整数`);
        return;
      }
    }
    saving.value = true;
    try {
      await SaveSettings({ name: props.name, values: values.value });
      message.success('配置已保存');
      emit('close');
    } catch {
      // 保留编辑内容，便于更正后重试。
    } finally {
      saving.value = false;
      emit('refresh');
    }
  }
</script>

<style scoped>
  .addon-settings {
    width: min(560px, 94vw);
  }
  .settings-fields {
    min-height: 80px;
    max-height: 60vh;
    overflow-y: auto;
  }
</style>
