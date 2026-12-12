import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    component: () => import('@/views/layout/Layout.vue'),
    children: [
      {
        path: '',
        name: 'Home',
        component: () => import('@/views/home/Home.vue'),
        beforeEnter: (to) => {
          if (to.query.category) {
            return { path: '/posts', query: to.query }
          }
          return true
        },
      },
      {
        path: 'posts',
        name: 'Posts',
        component: () => import('@/views/node/PostList.vue'),
      },
      {
        path: 'n/:slug',
        name: 'NodeDetail',
        component: () => import('@/views/node/NodeDetail.vue'),
        beforeEnter: (to) => (to.params.slug === 'home' ? '/' : true),
      },
      {
        path: 'categories',
        name: 'Categories',
        component: () => import('@/views/node/CategoryList.vue'),
      },
      {
        path: 'archives',
        name: 'Archives',
        component: () => import('@/views/node/ArchiveList.vue'),
      },
      {
        path: 'search',
        name: 'Search',
        component: () => import('@/views/search/Search.vue'),
      },
      {
        path: 'admin/editor/:slug?',
        name: 'Editor',
        component: () => import('@/views/admin/NodeEditor.vue'),
        beforeEnter: () => {
          const userInfo = JSON.parse(localStorage.getItem('userInfo') || '{}')
          if (userInfo.role === 1) return true
          window.dispatchEvent(new CustomEvent('app-error', { detail: '当前账号没有编辑权限。' }))
          return '/'
        },
      },
    ],
  },
  {
    path: '/oauth/callback',
    component: () => import('@/views/admin/OAuthCallback.vue'),
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
  },
]

export default createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) return savedPosition
    if (to.hash) return { el: to.hash, behavior: 'smooth', top: 80 }
    if (to.path === from.path && to.query.category !== from.query.category) {
      return false
    }
    return { top: 0 }
  },
})
