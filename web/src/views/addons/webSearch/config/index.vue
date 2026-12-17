<template>
  <div class="addon-config">
    <n-grid cols="24 300:1 600:24" :x-gap="12">
      <n-grid-item span="6">
        <n-card :bordered="false" size="small" class="proCard">
          <n-thing
            v-for="item in groups"
            :key="item.key"
            class="thing-cell"
            :class="{ 'thing-cell-on': activeGroup === item.key }"
            @click="switchGroup(item.key)"
          >
            <template #header>{{ item.name }}</template>
            <template #description>{{ item.fields.length }} 项配置</template>
          </n-thing>
          <n-empty v-if="!loading && !groups.length" description="暂无配置项" />
        </n-card>
      </n-grid-item>
      <n-grid-item span="18">
        <n-card
          :bordered="false"
          size="small"
          :title="activeGroupInfo?.name || '插件配置'"
          :loading="loading"
          class="proCard"
        >
          <n-alert v-if="error" type="error" title="操作失败" class="mb-4">{{
            error
          }}</n-alert>
          <n-form v-if="activeFields.length" :model="values" :disabled="saving">
            <n-form-item
              v-for="field in activeFields"
              :key="field.key"
              :label="field.name"
              :required="field.required"
            >
              <n-switch
                v-if="field.type === 'switch'"
                v-model:value="values[field.key] as boolean"
              />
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
              <n-input
                v-else-if="field.key === 'hotTerms' || field.key === 'blockedTerms'"
                v-model:value="values[field.key] as string"
                type="textarea"
                :autosize="{ minRows: 5, maxRows: 12 }"
                :count-graphemes="countCharacters"
                :maxlength="500"
                show-count
              />
              <n-input
                v-else
                v-model:value="values[field.key] as string"
                :type="field.type === 'textarea' ? 'textarea' : 'text'"
              />
              <template v-if="field.tip" #feedback>{{ field.tip }}</template>
            </n-form-item>
          </n-form>
          <n-empty
            v-else-if="!loading && groups.length"
            description="当前分组暂无配置项"
          />
          <n-space class="mt-4">
            <n-button :loading="loading" @click="loadSettings"
              >重新读取</n-button
            >
            <n-button
              type="primary"
              :disabled="!fields.length"
              :loading="saving"
              @click="saveSettings"
            >
              保存全部配置
            </n-button>
          </n-space>
        </n-card>
      </n-grid-item>
    </n-grid>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { setRouteQuery } from "@/utils/urlUtils";
import { getAddonSettings, saveAddonSettings, type SettingGroup } from "@/api/addons/webSearch/config";
import { fields, groups, values } from "./state";

const loading = ref(false);
const saving = ref(false);
const error = ref("");
const route = useRoute();
const activeGroup = ref("");
const activeGroupInfo = computed(() => groups.value.find((group) => group.key === activeGroup.value));
const activeFields = computed(() => activeGroupInfo.value?.fields ?? []);

watch(
  () => route.query.group,
  (group) => {
    const requested = typeof group === "string" ? group : "";
    const matched = groups.value.find((item) => item.key === requested || item.name === requested);
    activeGroup.value = matched?.key ?? groups.value[0]?.key ?? "";
  },
  { immediate: true },
);
watch(groups, (items) => {
  if (!items.some((item) => item.key === activeGroup.value)) {
    activeGroup.value = items[0]?.key ?? "";
  }
});

function switchGroup(key: string) {
  if (key === activeGroup.value) return;
  activeGroup.value = key;
  setRouteQuery("group", key).catch(() => {});
}

function legacyGroups(items: typeof fields.value): SettingGroup[] {
  const byName = new Map<string, SettingGroup>();
  for (const field of items) {
    const name = field.group?.trim() || "基本设置";
    const key = `legacy_${name}`;
    const group = byName.get(key) ?? { key, name, fields: [] };
    group.fields.push({ key: field.key, name: field.label, type: field.type, value: field.default, required: field.required, tip: field.help, options: field.options });
    byName.set(key, group);
  }
  return [...byName.values()];
}

async function loadSettings() {
  loading.value = true;
  error.value = "";
  try {
    const result = await getAddonSettings();
    fields.value = result.fields ?? [];
    groups.value = result.groups ?? legacyGroups(fields.value);
    values.value = Object.fromEntries(
      fields.value.map((field) => [
        field.key,
        result.values?.[field.key] ?? field.default,
      ]),
    );
    if (!groups.value.some((group) => group.key === activeGroup.value)) {
      activeGroup.value = groups.value[0]?.key ?? "";
    }
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : "读取插件配置失败";
  } finally {
    loading.value = false;
  }
}

async function saveSettings() {
  saving.value = true;
  error.value = "";
  try {
    await saveAddonSettings(values.value);
    await loadSettings();
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : "保存插件配置失败";
  } finally {
    saving.value = false;
  }
}

function countCharacters(value: string) {
  return Array.from(value).length;
}

onMounted(() => {
  if (!fields.value.length) loadSettings();
});
</script>

<style lang="less" scoped>
.thing-cell {
  margin: 0 -16px 10px;
  padding: 5px 16px;

  &:hover {
    background: #f3f3f3;
    cursor: pointer;
  }
}

.thing-cell-on {
  background: #f0faff;
  color: #2d8cf0;

  ::v-deep(.n-thing-main .n-thing-header .n-thing-header__title) {
    color: #2d8cf0;
  }

  &:hover {
    background: #f0faff;
  }
}
</style>
