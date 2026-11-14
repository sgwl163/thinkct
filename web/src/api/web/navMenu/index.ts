import { http, jumpExport } from '@/utils/http/axios';

// 获取导航菜单列表
export function List(params) {
  return http.request({
    url: '/navMenu/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除导航菜单
export function Delete(params) {
  return http.request({
    url: '/navMenu/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑导航菜单
export function Edit(params) {
  return http.request({
    url: '/navMenu/edit',
    method: 'POST',
    params,
  });
}

// 修改导航菜单状态
export function Status(params) {
  return http.request({
    url: '/navMenu/status',
    method: 'POST',
    params,
  });
}

// 获取导航菜单指定详情
export function View(params) {
  return http.request({
    url: '/navMenu/view',
    method: 'GET',
    params,
  });
}

// 获取导航菜单最大排序
export function MaxSort() {
  return http.request({
    url: '/navMenu/maxSort',
    method: 'GET',
  });
}

// 导出导航菜单
export function Export(params) {
  jumpExport('/navMenu/export', params);
}

// 获取导航菜单关系树选项
export function TreeOption() {
  return http.request({
    url: '/navMenu/treeOption',
    method: 'GET',
  });
}