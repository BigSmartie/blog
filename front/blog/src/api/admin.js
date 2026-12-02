import request from '@/utils/request'

// 新建或更新节点
export function upsertNode(data) {
  return request.post('/admin/node', data)
}

// 上传图片
// data 是一个 FormData 对象
export function uploadImage(formData) {
  return request.post('/admin/upload', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}
// 删除节点
export function deleteNode(id) {
  return request.delete(`/admin/node/${id}`)
}

// 导入 Markdown (POST /admin/import)
export function importNode(data) {
  return request.post('/admin/import', data)
}
