import request from '@/utils/request'

export function getComments(nodeId) {
  return request.get(`/comments?node_id=${nodeId}`)
}

export function createComment(data) {
  return request.post('/comment', data)
}

export function deleteComment(id) {
  return request.delete(`/admin/comment/${id}`)
}
