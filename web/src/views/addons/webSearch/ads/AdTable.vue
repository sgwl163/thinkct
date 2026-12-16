<template>
  <n-card :title="title" :bordered="false" class="proCard">
    <n-empty v-if="!can(`${page}/list`)" description="无查看权限" />
    <template v-else>
      <slot name="intro"></slot>
      <BasicForm @register="register" @submit="apply" @reset="apply" @keyup.enter="submit()" />
      <n-alert v-if="failed" type="error">读取失败，请重新查询。</n-alert>
      <n-alert v-else-if="stats && collecting === false" type="warning"
        >当前未采集广告事件，仍可查看已有记录。</n-alert
      >
      <BasicTable
        ref="table"
        :request="load"
        :columns="columns"
        :action-column="actionColumn"
        :row-key="rowKey"
        :scroll-x="width"
        :resize-height-offset="-10000"
      >
        <template #tableTitle><slot></slot></template>
        <template #empty>{{ failed ? '读取失败' : '当前筛选条件下没有数据' }}</template>
      </BasicTable></template
    ></n-card
  >
</template>
<script setup lang="ts">
  import { ref } from 'vue';
  import { useRoute } from 'vue-router';
  import { useMessage } from 'naive-ui';
  import { differenceInCalendarDays, format } from 'date-fns';
  import { BasicForm, useForm, type FormSchema } from '@/components/Form';
  import { BasicTable } from '@/components/Table';
  import { defRangeShortcuts } from '@/utils/dateUtil';
  import { can, options, loadOptions } from './model';
  import type { PageParams, PageResult } from '@/api/addons/webSearch/ads/types';
  const props = defineProps<{
    page: string;
    title: string;
    columns: any[];
    actionColumn?: object;
    request: (params: PageParams) => Promise<PageResult<unknown>>;
    width: number;
  }>();
  const table = ref(),
    collecting = ref<boolean>(),
    failed = ref(false);
  const { page } = props;
  const message = useMessage();
  const query = useRoute().query;
  const stats = ['reports', 'keywords'].includes(page);
  const initial: Partial<PageParams> = {};
  if (can(`${page}/list`)) loadOptions();
  const schemas: FormSchema[] = [
    {
      field: 'keyword',
      component: 'NInput',
      label: '关键词',
      componentProps: { clearable: true, placeholder: '输入关键词' },
    },
  ];
  if (page !== 'reports') {
    const type =
      page === 'applications' ? 'application' : page === 'advertisers' ? 'enabled' : 'campaign';
    initial.status = typeof query.status === 'string' ? query.status : undefined;
    schemas.push({
      field: 'status',
      component: 'NSelect',
      label: '状态',
      defaultValue: initial.status,
      componentProps: { options: options(type), clearable: true },
    });
  }
  if (page !== 'advertisers')
    schemas.push({
      field: 'slot',
      component: 'NSelect',
      label: '广告位',
      componentProps: { options: options('slot', page === 'applications'), clearable: true },
    });
  function idField(
    field: 'ownerId' | 'advertiserId' | 'campaignId' | 'version' | 'keywordId',
    label: string
  ) {
    const id = Number(query[field]);
    if (Number.isSafeInteger(id) && id > 0) initial[field] = id;
    schemas.push({
      field,
      label,
      defaultValue: initial[field],
      component: 'NInputNumber',
      componentProps: { min: 1, precision: 0, clearable: true, placeholder: `输入${label}` },
    });
  }
  if (page === 'campaigns') {
    if (query.expiring === '1') initial.expiring = true;
    schemas.push({
      field: 'expiring',
      label: '到期提醒',
      component: 'NSelect',
      defaultValue: initial.expiring ? 1 : undefined,
      componentProps: {
        clearable: true,
        placeholder: '全部档期',
        options: [{ label: '7 天内到期（已审核）', value: 1 }],
      },
    });
  }
  if (page === 'applications') idField('ownerId', '负责人 ID');
  if (stats || page === 'campaigns') {
    idField('advertiserId', '广告主 ID');
    idField('campaignId', '计划 ID');
  }
  if (stats) {
    idField('version', '计划版本');
    if (page === 'reports') idField('keywordId', '词条 ID');
    initial.days = 7;
    schemas.push({
      field: 'days',
      label: '统计时段',
      component: 'NSelect',
      defaultValue: 7,
      componentProps: { options: [1, 7, 30].map((value) => ({ value, label: `近 ${value} 天` })) },
    });
  }
  if (stats || page === 'applications')
    schemas.push({
      field: 'dates',
      label: stats ? '指定日期' : '申请日期',
      component: 'NDatePicker',
      componentProps: { type: 'daterange', clearable: true, shortcuts: defRangeShortcuts() },
    });
  const [register, { submit, setFieldsValue }] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4' },
    labelWidth: 90,
    schemas: ref(schemas),
  });
  let filters = { ...initial };
  function apply(values: Record<string, any> = {}) {
    const { dates, ...rest } = values;
    if (stats && dates?.length === 2 && differenceInCalendarDays(dates[1], dates[0]) >= 30) {
      message.warning('统计日期范围最多为 30 天');
      return;
    }
    filters = Object.fromEntries(Object.entries(rest).filter(([, v]) => v != null && v !== ''));
    if (filters.expiring) filters.expiring = true;
    if (dates?.length === 2) {
      filters.from = format(new Date(dates[0]), 'yyyy-MM-dd');
      filters.to = format(new Date(dates[1]), 'yyyy-MM-dd');
      delete filters.days;
    }
    table.value?.reload({ page: 1 });
  }
  let latest: Promise<PageResult<unknown>>;
  function load(p: PageParams) {
    if (!can(`${page}/list`))
      return Promise.resolve({ ...p, list: [], pageCount: 0, totalCount: 0 });
    const pending: Promise<PageResult<unknown>> = props.request({ ...filters, ...p }).then(
      (result) => {
        if (latest !== pending) return latest;
        failed.value = false;
        collecting.value = result.collecting;
        return result;
      },
      (error) => {
        if (latest !== pending) return latest;
        failed.value = true;
        throw error;
      }
    );
    latest = pending;
    return pending;
  }
  function rowKey(row) {
    return (
      row.id ??
      JSON.stringify([
        row.date,
        row.advertiserId,
        row.campaignId,
        row.version,
        row.slot,
        row.keywordId,
        row.text,
        row.mode,
        row.negative,
      ])
    );
  }
  function reloadKeywords(id: number, version: number) {
    if (filters.version && (!filters.campaignId || filters.campaignId === id)) {
      filters.version = version;
      void setFieldsValue({ version });
    }
    table.value?.reload({ page: 1 });
  }
  defineExpose({
    firstPage: () => table.value?.reload({ page: 1 }),
    reload: () => table.value?.reload(),
    reloadKeywords,
  });
</script>
<style scoped>
  .proCard :deep(td) {
    font-variant-numeric: tabular-nums;
  }
</style>
