<template>
  <n-modal
    show
    preset="card"
    :title="`插件配置 · ${name}`"
    :style="{ width: dialogWidth, maxWidth: '94vw' }"
    :mask-closable="false"
    :closable="!saving"
    :close-on-esc="!saving"
    @update:show="emit('close')"
  >
    <n-spin :show="loading">
      <n-form
        :disabled="!canSave || saving"
        label-placement="left"
        :label-width="100"
        class="settings-fields"
        @submit.prevent
      >
        <template v-for="group in groups" :key="group.key">
          <n-divider title-placement="left">{{ group.name }}</n-divider>
          <n-form-item
            v-for="field in group.fields"
            :key="field.key"
            :label="field.name"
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
            <template v-if="field.tip" #feedback>{{ field.tip }}</template>
          </n-form-item>
        </template>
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
  import { adaModalWidth } from '@/utils/hotgo';
  import {
    Settings,
    SaveSettings,
    type SettingGroup,
    type LegacySettingField,
    type SettingValue,
  } from '@/api/develop/addons';

  const props = defineProps<{ name: string; canSave: boolean }>();
  const dialogWidth = adaModalWidth(640);
  const emit = defineEmits(['close', 'refresh']);
  const message = useMessage();
  const loading = ref(true);
  const saving = ref(false);
  const fields = ref<LegacySettingField[]>([]);
  const groups = ref<SettingGroup[]>([]);
  const values = ref<Record<string, SettingValue>>({});

  onMounted(async () => {
    try {
      const data = await Settings(props.name);
      fields.value = data.fields ?? [];
      groups.value = data.groups ?? legacyGroups(fields.value);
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

  function legacyGroups(items: LegacySettingField[]): SettingGroup[] {
    const byName = new Map<string, SettingGroup>();
    for (const field of items) {
      const name = field.group?.trim() || '基本设置';
      const key = `legacy_${name}`;
      const group = byName.get(key) ?? { key, name, fields: [] };
      group.fields.push({
        key: field.key,
        name: field.label,
        type: field.type,
        value: field.default,
        required: field.required,
        tip: field.help,
        options: field.options,
      });
      byName.set(key, group);
    }
    return [...byName.values()];
  }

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
  .settings-fields {
    min-height: 80px;
    max-height: 60vh;
    overflow-y: auto;
  }
</style>
