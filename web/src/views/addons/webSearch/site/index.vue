<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="搜索站点">
        管理允许抓取的公开网站，并从此处启动抓取任务。
      </n-card>
    </div>
    <n-card :bordered="false" class="proCard">
      <BasicForm
        ref="searchFormRef"
        @register="register"
        @submit="reloadTable"
        @reset="reloadTable"
        @keyup.enter="reloadTable"
      />
      <BasicTable
        ref="actionRef"
        :columns="columns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :action-column="actionColumn"
        :scroll-x="1500"
        :resize-height-offset="-10000"
      >
        <template #tableTitle>
          <n-space>
            <n-button
              v-if="hasPermission(['/webSearch/site/access-check'])"
              type="primary"
              @click="openAccessCheck()"
              >检查 URL 访问</n-button
            >
            <n-button
              v-if="hasPermission(['/webSearch/site/preview'])"
              type="primary"
              @click="openSearchPreview()"
              >搜索测试</n-button
            >
            <n-button type="primary" @click="addSite" v-if="hasPermission(['/webSearch/site/edit'])"
              >添加站点</n-button
            >
          </n-space>
        </template>
      </BasicTable>
    </n-card>

    <n-modal
      v-model:show="showModal"
      preset="dialog"
      style="width: min(660px, 96vw)"
      :show-icon="false"
      :mask-closable="false"
      :title="form.id ? '编辑搜索站点' : '添加搜索站点'"
    >
      <n-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-placement="left"
        label-width="120"
        class="py-4"
        style="max-height: 70vh; overflow-y: auto"
      >
        <n-form-item label="站点名称" path="name"
          ><n-input v-model:value="form.name" maxlength="120" placeholder="例如：产品文档"
        /></n-form-item>
        <n-form-item label="起始 URL" path="startUrl"
          ><n-input v-model:value="form.startUrl" placeholder="https://example.com/"
        /></n-form-item>
        <n-form-item label="站点 Logo" path="logoUrl">
          <n-space vertical class="w-full">
            <n-input
              v-model:value="form.logoUrl"
              clearable
              placeholder="输入图片地址，或从下方上传/选择图片"
            />
            <FileChooser v-model:value="form.logoUrl" file-type="image" />
          </n-space>
        </n-form-item>
        <n-form-item label="站点子链接" path="siteLinks">
          <n-dynamic-input v-model:value="form.siteLinks" :on-create="createSiteLink" :max="12">
            <template #default="{ value }">
              <n-space vertical class="w-full">
                <n-input v-model:value="value.title" maxlength="120" placeholder="链接名称" />
                <n-input v-model:value="value.url" placeholder="https://example.com/section" />
                <n-space>
                  <n-input-number v-model:value="value.sort" :min="0" :precision="0" />
                  <n-select v-model:value="value.status" :options="statusOptions" class="w-24" />
                </n-space>
              </n-space>
            </template>
          </n-dynamic-input>
        </n-form-item>
        <n-form-item label="允许主机名" path="allowedHostsText"
          ><n-input
            v-model:value="form.allowedHostsText"
            type="textarea"
            placeholder="每行一个主机名；起始 URL 主机名会自动加入"
        /></n-form-item>
        <n-form-item label="包含路径">
          <n-input
            v-model:value="form.includeText"
            type="textarea"
            :rows="2"
            placeholder="每行一条，例如 /docs/ 或 /news/；留空不限"
          />
        </n-form-item>
        <n-form-item label="排除路径">
          <n-input
            v-model:value="form.excludeText"
            type="textarea"
            :rows="2"
            placeholder="每行一条，例如 /docs/private/ 或 /*?*preview="
          />
        </n-form-item>
        <n-alert type="info" :show-icon="false" class="mb-4">
          起始 URL 也需符合规则。按路径和查询串前缀匹配，区分大小写；* 匹配任意字符，末尾 $
          表示精确结束。排除优先。若从首页进入 /docs/，请另外添加 /$。每类最多 50 条，每条最多 300
          字节、3 个 *。修改后请按需重抓；旧索引不会自动删除，需另行清理。
        </n-alert>
        <n-form-item label="状态" path="status"
          ><n-select v-model:value="form.status" :options="statusOptions"
        /></n-form-item>
        <n-form-item label="单次页面上限" path="maxPages"
          ><n-input-number v-model:value="form.maxPages" :min="1" :max="5000"
        /></n-form-item>
        <n-form-item label="收录方式" path="crawlMode">
          <n-select v-model:value="form.crawlMode" :options="crawlModeOptions" />
        </n-form-item>
        <n-form-item v-if="form.crawlMode === 'links'" label="抓取深度" path="maxDepth">
          <n-input-number v-model:value="form.maxDepth" :min="1" :max="8" :precision="0" />
        </n-form-item>
        <n-form-item label="QP 权重" path="qpWeight">
          <n-input-number
            v-model:value="form.qpWeight"
            :min="0.1"
            :max="10"
            :step="0.1"
            :precision="2"
          />
          <n-text depth="3" class="ml-2">默认 1.00，作为该站自然结果相关性得分的倍数。</n-text>
        </n-form-item>
        <n-form-item label="请求间隔（毫秒）" path="requestIntervalMs"
          ><n-input-number
            v-model:value="form.requestIntervalMs"
            :min="250"
            :max="30000"
            :step="250"
        /></n-form-item>
      </n-form>
      <template #action>
        <n-space
          ><n-button @click="showModal = false">取消</n-button
          ><n-button type="primary" :loading="saving" @click="saveSite">保存</n-button></n-space
        >
      </template>
    </n-modal>

    <n-modal
      v-model:show="showAccessModal"
      preset="card"
      title="检查目标 URL 访问状态"
      style="width: min(680px, 96vw)"
      :mask-closable="false"
    >
      <n-form label-placement="left" label-width="100">
        <n-form-item label="站点"
          ><n-select
            v-model:value="accessForm.siteId"
            :options="
              siteRows.map((site) => ({ label: `${site.name} (#${site.id})`, value: site.id }))
            "
        /></n-form-item>
        <n-form-item label="目标 URL"
          ><n-input v-model:value="accessForm.url" placeholder="https://example.org/path"
        /></n-form-item>
      </n-form>
      <n-alert
        v-if="accessResult"
        :type="accessResult.accessible ? 'success' : 'warning'"
        :show-icon="true"
        class="mb-3"
      >
        {{ accessResult.reason }}<br />HTTP 状态：{{
          accessResult.status || '无响应状态'
        }}；配置范围：{{ accessResult.allowedByConfig ? '允许' : '不允许' }}
        <div v-if="accessResult.title">页面标题：{{ accessResult.title }}</div>
        <div v-if="accessResult.finalUrl">最终 URL：{{ accessResult.finalUrl }}</div>
      </n-alert>
      <template #footer
        ><n-space justify="end"
          ><n-button @click="showAccessModal = false">关闭</n-button
          ><n-button
            type="primary"
            :loading="checkingAccess"
            :disabled="!accessForm.siteId || !accessForm.url"
            @click="checkAccess"
            >检查</n-button
          ></n-space
        ></template
      >
    </n-modal>
    <n-modal
      v-model:show="showCleanupModal"
      preset="card"
      title="规则变更影响的索引"
      style="width: min(760px, 96vw)"
      :mask-closable="false"
    >
      <n-alert type="warning" :show-icon="true" class="mb-4">
        当前规则不再允许 {{ cleanupPreview?.count || 0 }} 条已索引 URL，下面最多显示前 100
        条示例。每次最多清理 500 条，清理会同步删除文档、正文和图片；规则变更后请重新预览。
      </n-alert>
      <n-list bordered v-if="cleanupPreview?.urls?.length">
        <n-list-item v-for="url in cleanupPreview.urls" :key="url"
          ><n-ellipsis :tooltip="true">{{ url }}</n-ellipsis></n-list-item
        >
      </n-list>
      <n-empty v-else description="没有需要清理的索引" />
      <n-alert v-if="cleanupPreview?.hasMore" type="info" :show-icon="false" class="mt-3"
        >待清理数量超过单次上限；本次完成后可再次预览并继续分批清理。</n-alert
      >
      <template #footer>
        <n-space justify="end"
          ><n-button @click="showCleanupModal = false">关闭</n-button
          ><n-button
            type="error"
            v-if="hasPermission(['/webSearch/site/cleanup-apply'])"
            :disabled="!cleanupPreview?.count"
            :loading="cleaning"
            @click="confirmCleanup"
            >确认清理最多 500 条</n-button
          ></n-space
        >
      </template>
    </n-modal>
    <SearchPreview ref="searchPreviewRef" :sites="siteRows" />
  </div>
</template>

<script lang="ts" setup>
  import { computed, h, onMounted, reactive, ref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import {
    List,
    Crawl,
    Delete,
    Edit,
    CleanupPreview,
    CleanupApply,
    AccessCheck,
    type SearchSite,
    type SiteLink,
  } from '@/api/addons/webSearch/site';
  import { useDictStore } from '@/store/modules/dict';
  import SearchPreview from './SearchPreview.vue';
  import FileChooser from '@/components/FileChooser/index.vue';

  const dict = useDictStore();
  const crawlModeKey = 'WebSearchSiteCrawlMode';
  const crawlModeOptions = dict.getOption(crawlModeKey);
  const statusOptions = computed(() => dict.getOptionUnRef('sys_normal_disable'));
  onMounted(() => dict.loadOptions([crawlModeKey, 'sys_normal_disable']));

  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const searchPreviewRef = ref<InstanceType<typeof SearchPreview>>();
  const siteRows = ref<SearchSite[]>([]);
  const formRef = ref<any>();
  const showModal = ref(false);
  const saving = ref(false);
  const showCleanupModal = ref(false);
  const showAccessModal = ref(false);
  const checkingAccess = ref(false);
  const accessResult = ref<any>(null);
  const accessForm = reactive({ siteId: null as number | null, url: '' });
  const cleaning = ref(false);
  const cleanupSite = ref<SearchSite | null>(null);
  const cleanupPreview = ref<any>(null);
  const startingCrawl = reactive(new Set<number>());
  const form = reactive({
    id: 0,
    name: '',
    startUrl: '',
    logoUrl: '',
    siteLinks: [] as SiteLink[],
    allowedHostsText: '',
    includeText: '',
    excludeText: '',
    status: 1,
    maxPages: 500,
    crawlMode: 'links',
    maxDepth: 3,
    requestIntervalMs: 1000,
    qpWeight: 1,
  });
  const rules = {
    name: { required: true, message: '请输入站点名称', trigger: 'blur' },
    startUrl: {
      required: true,
      type: 'url',
      message: '请输入有效的 HTTP 或 HTTPS URL',
      trigger: ['blur', 'input'],
    },
    maxPages: { required: true, type: 'number', message: '请设置页面上限', trigger: 'change' },
    maxDepth: { required: true, type: 'number', message: '请设置抓取深度', trigger: 'change' },
    qpWeight: { required: true, type: 'number', message: '请设置 QP 权重', trigger: 'change' },
    requestIntervalMs: {
      required: true,
      type: 'number',
      message: '请设置请求间隔',
      trigger: 'change',
    },
  };
  const columns = [
    { title: 'ID', key: 'id', width: 80 },
    { title: '名称', key: 'name', width: 160 },
    { title: '起始 URL', key: 'startUrl', width: 280, ellipsis: { tooltip: true } },
    {
      title: '允许主机名',
      key: 'allowedHosts',
      width: 220,
      render: (row: SearchSite) => row.allowedHosts?.join(', ') || '—',
    },
    {
      title: '状态',
      key: 'status',
      width: 90,
      render: (row: SearchSite) => dict.getLabel('sys_normal_disable', row.status),
    },
    {
      title: '页面上限 / 深度',
      key: 'limits',
      width: 140,
      render: (row: SearchSite) => `${row.maxPages} / ${row.maxDepth}`,
    },
    {
      title: 'QP 权重',
      key: 'qpWeight',
      width: 110,
      render: (row: SearchSite) => (row.qpWeight ?? 1).toFixed(2),
    },
    {
      title: '请求间隔',
      key: 'requestIntervalMs',
      width: 120,
      render: (row: SearchSite) => `${row.requestIntervalMs} ms`,
    },
    {
      title: '上次抓取',
      key: 'lastCrawledAt',
      width: 180,
      render: (row: SearchSite) => row.lastCrawledAt || '—',
    },
    {
      title: '最近错误',
      key: 'lastError',
      width: 220,
      ellipsis: { tooltip: true },
      render: (row: SearchSite) => row.lastError || '—',
    },
  ];
  const actionColumn = reactive({
    width: 260,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(row: SearchSite) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          { label: '编辑', auth: ['/webSearch/site/edit'], onClick: () => editSite(row) },
          {
            label: startingCrawl.has(row.id) ? '提交中...' : '立即抓取',
            auth: ['/webSearch/site/crawl'],
            ifShow: () => row.status === 1,
            disabled: startingCrawl.has(row.id),
            onClick: () => startCrawl(row),
          },
        ],
        dropDownActions: [
          {
            label: '预览索引清理',
            key: 'cleanup',
            auth: ['/webSearch/site/cleanup-preview'],
          },
          {
            label: '测试搜索',
            key: 'preview',
            auth: ['/webSearch/site/preview'],
            ifShow: () => row.status === 1,
          },
          { label: '删除', key: 'delete', auth: ['/webSearch/site/delete'] },
        ],
        select: (key: string) => {
          if (key === 'cleanup') return previewCleanup(row);
          if (key === 'preview') return openSearchPreview('', row);
          if (key === 'delete') return confirmDelete(row);
        },
      });
    },
  });
  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas: [
      {
        field: 'keyword',
        component: 'NInput',
        label: '站点查找',
        componentProps: { placeholder: '按站点名称或起始网址搜索', clearable: true },
      },
      {
        field: 'status',
        component: 'NSelect',
        label: '状态',
        componentProps: {
          options: computed(() => [{ label: '全部', value: 0 }, ...statusOptions.value]),
          clearable: true,
        },
      },
    ],
  });

  const loadDataTable = async (page) => {
    const result = await List({ ...searchFormRef.value?.formModel, ...page });
    siteRows.value = result.list || [];
    return result;
  };
  function openSearchPreview(query = '', site?: SearchSite) {
    searchPreviewRef.value?.open(query, site);
  }
  function openAccessCheck() {
    accessForm.siteId = siteRows.value.find((site) => site.status === 1)?.id || null;
    accessForm.url = '';
    accessResult.value = null;
    showAccessModal.value = true;
  }
  async function checkAccess() {
    if (!accessForm.siteId || !accessForm.url.trim() || checkingAccess.value) return;
    checkingAccess.value = true;
    try {
      accessResult.value = await AccessCheck({
        siteId: accessForm.siteId,
        url: accessForm.url.trim(),
      });
    } finally {
      checkingAccess.value = false;
    }
  }
  async function previewCleanup(site: SearchSite) {
    cleanupSite.value = site;
    cleanupPreview.value = await CleanupPreview({ siteId: site.id });
    showCleanupModal.value = true;
  }
  function confirmCleanup() {
    if (!cleanupSite.value || cleaning.value) return;
    dialog.warning({
      title: '确认删除不符合规则的索引？',
      content: `站点“${cleanupSite.value.name}”将删除预览列出的索引条目及对应正文和图片。每次最多删除 500 条。`,
      positiveText: '确认清理',
      negativeText: '取消',
      onPositiveClick: async () => {
        cleaning.value = true;
        try {
          const result = await CleanupApply({
            siteId: cleanupSite.value!.id,
            rulesHash: cleanupPreview.value.rulesHash,
          });
          message.success(
            `已清理 ${result.deleted} 条索引${result.hasMore ? '；仍有后续数据，请重新预览后继续' : ''}`
          );
          cleanupPreview.value = await CleanupPreview({ siteId: cleanupSite.value!.id });
          reloadTable();
        } finally {
          cleaning.value = false;
        }
      },
    });
  }
  function reloadTable() {
    actionRef.value?.reload();
  }
  function resetForm(site?: SearchSite) {
    const depth = site?.maxDepth ?? 3;
    Object.assign(form, {
      id: site?.id || 0,
      name: site?.name || '',
      startUrl: site?.startUrl || '',
      logoUrl: site?.logoUrl || '',
      siteLinks: site?.siteLinks?.map((link) => ({ ...link })) || [],
      allowedHostsText: site?.allowedHosts?.join('\n') || '',
      includeText: site?.includePatterns?.join('\n') || '',
      excludeText: site?.excludePatterns?.join('\n') || '',
      status: site?.status || 1,
      maxPages: site?.maxPages || 500,
      crawlMode: depth === 0 ? 'single' : 'links',
      maxDepth: depth || 3,
      requestIntervalMs: site?.requestIntervalMs || 1000,
      qpWeight: site?.qpWeight ?? 1,
    });
  }
  function addSite() {
    resetForm();
    showModal.value = true;
  }
  function editSite(site: SearchSite) {
    resetForm(site);
    showModal.value = true;
  }
  function createSiteLink(): SiteLink {
    return { title: '', url: '', sort: form.siteLinks.length, status: 1 };
  }
  function patternLines(text: string) {
    return text
      .split('\n')
      .map((line) => line.trim())
      .filter(Boolean);
  }
  async function saveSite() {
    try {
      await formRef.value?.validate();
      saving.value = true;
      await Edit({
        id: form.id,
        name: form.name.trim(),
        startUrl: form.startUrl.trim(),
        logoUrl: form.logoUrl.trim(),
        siteLinks: form.siteLinks.map((link) => ({ ...link })),
        allowedHosts: form.allowedHostsText
          .split(/[\n,，]/)
          .map((host) => host.trim())
          .filter(Boolean),
        includePatterns: patternLines(form.includeText),
        excludePatterns: patternLines(form.excludeText),
        status: form.status,
        maxPages: form.maxPages,
        maxDepth: form.crawlMode === 'single' ? 0 : form.maxDepth,
        requestIntervalMs: form.requestIntervalMs,
        qpWeight: form.qpWeight,
      });
      message.success('站点已保存');
      showModal.value = false;
      reloadTable();
    } finally {
      saving.value = false;
    }
  }
  function startCrawl(site: SearchSite) {
    if (startingCrawl.has(site.id)) return;
    dialog.warning({
      title: '立即抓取',
      content: `为“${site.name}”创建抓取任务？请求会立即受理，抓取进度请到任务列表查看。`,
      positiveText: '立即执行',
      negativeText: '取消',
      onPositiveClick: async () => {
        startingCrawl.add(site.id);
        try {
          const result = await Crawl({ siteId: site.id });
          message.success(`抓取任务 #${result.jobId} 已受理，后台将立即尝试执行`);
          reloadTable();
        } finally {
          startingCrawl.delete(site.id);
        }
      },
    });
  }
  function confirmDelete(site: SearchSite) {
    dialog.warning({
      title: '删除站点',
      content: `确定删除站点“${site.name}”？`,
      positiveText: '删除',
      negativeText: '取消',
      onPositiveClick: async () => {
        await Delete({ ids: [site.id] });
        message.success('站点已删除');
        reloadTable();
      },
    });
  }
</script>
