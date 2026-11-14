import { http, jumpExport } from '@/utils/http/axios';

// 获取站点轮播列表
export function List(params) {
  return http.request({
    url: '/webCarousel/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除站点轮播
export function Delete(params) {
  return http.request({
    url: '/webCarousel/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑站点轮播
export function Edit(params) {
  return http.request({
    url: '/webCarousel/edit',
    method: 'POST',
    params,
  });
}

// 修改站点轮播状态
export function Status(params) {
  return http.request({
    url: '/webCarousel/status',
    method: 'POST',
    params,
  });
}

// 获取站点轮播指定详情
export function View(params) {
  return http.request({
    url: '/webCarousel/view',
    method: 'GET',
    params,
  });
}

// 获取站点轮播最大排序
export function MaxSort() {
  return http.request({
    url: '/webCarousel/maxSort',
    method: 'GET',
  });
}

// 导出站点轮播
export function Export(params) {
  jumpExport('/webCarousel/export', params);
}