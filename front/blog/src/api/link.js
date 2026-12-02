import request from '@/utils/request'

export function getLinks() {
  return request.get('/links')
}

// 简单的添加友链接口 (Admin用)
export function createLink(data) {
  return request.post('/admin/link', data)
}

export function deleteLink(id) {
  return request.delete(`/admin/link/${id}`)
}
