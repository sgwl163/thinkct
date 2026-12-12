import { http } from '@/utils/http/axios';

export function List(params) {
  return http.request({
    url: '/addons/list',
    method: 'get',
    params,
  });
}

export function View(params) {
  return http.request({
    url: '/addons/view',
    method: 'GET',
    params,
  });
}

export function Status(params) {
  return http.request({
    url: '/addons/status',
    method: 'POST',
    params,
  });
}

export function Build(params) {
  return http.request({
    url: '/addons/build',
    method: 'post',
    params,
  });
}

export function Install(params) {
  return http.request({
    url: '/addons/install',
    method: 'post',
    params,
  });
}

export function Upgrade(params) {
  return http.request({
    url: '/addons/upgrade',
    method: 'post',
    params,
  });
}

export function UnInstall(params) {
  return http.request({
    url: '/addons/uninstall',
    method: 'post',
    params,
  });
}

export const maintenancePaths = {
  inventory: '/addons/inventory',
  submit: '/addons/submitJob',
  status: '/addons/jobStatus',
  upload: '/addons/uploadZip',
  confirm: '/addons/confirmJob',
  download: '/addons/downloadZip',
};

const quietRequest = { isShowErrorMessage: false };

export type JobAction = 'uninstall' | 'pack' | 'delete' | 'restore';

export interface AddonInventory {
  name: string;
  version: string;
  namespace: string;
  tables: string[];
  shared: string[];
  blocked: string;
  actions: JobAction[];
}

export interface AddonJob {
  id: string;
  name: string;
  version: string;
  action: JobAction | 'import';
  status: 'pending' | 'running' | 'confirm' | 'done' | 'failed';
  phase?: string;
  message?: string;
  summary?: string;
  download?: boolean;
}

export function Inventory(name: string) {
  return http.request<AddonInventory>(
    { url: maintenancePaths.inventory, method: 'get', params: { name } },
    quietRequest
  );
}

export function SubmitJob(params: {
  name: string;
  version: string;
  action: JobAction;
  confirmName: string;
}) {
  return http.request<AddonJob>(
    { url: maintenancePaths.submit, method: 'post', params },
    quietRequest
  );
}

export function JobStatus(id: string, signal: AbortSignal) {
  return http.request<AddonJob>(
    { url: maintenancePaths.status, method: 'get', params: { id }, signal },
    quietRequest
  );
}

export function UploadZip(file: File) {
  const params = new FormData();
  params.append('file', file);
  return http.request<AddonJob>(
    {
      url: maintenancePaths.upload,
      method: 'post',
      params,
      headers: { 'Content-Type': 'multipart/form-data' },
    },
    quietRequest
  );
}

export function ConfirmJob(id: string) {
  return http.request<AddonJob>(
    { url: maintenancePaths.confirm, method: 'post', params: { id } },
    quietRequest
  );
}

export async function DownloadZip(id: string) {
  const blob = await http.request<Blob>(
    { url: maintenancePaths.download, method: 'get', params: { id }, responseType: 'blob' },
    { ...quietRequest, isTransformResponse: false }
  );
  // Rejected downloads can still arrive as a JSON error envelope over HTTP 200.
  const signature = new Uint8Array(await blob.slice(0, 4).arrayBuffer());
  if (signature[0] !== 0x50 || signature[1] !== 0x4b || signature[2] !== 3 || signature[3] !== 4) {
    const error = /json/i.test(blob.type)
      ? await blob
          .text()
          .then(JSON.parse)
          .catch(() => null)
      : null;
    throw new Error(error?.message || '服务器未返回有效的 ZIP 文件');
  }
  return blob;
}
