import request from '@/utils/request'

// 获取导航树
export function getNavTree() {
  return request.get('/nodes/tree')
}

// 获取节点详情 (稍后用到)
export function getNodeDetail(slug) {
  return request.get(`/node/${slug}`)
}

export const searchNodes = (keyword) => {
  return request({
    url: '/nodes/search',
    method: 'get',
    params: { keyword }
  })
}

export const getRecentNodes = () => {
  return request.get('/nodes/recent')
}
