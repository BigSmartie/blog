<template>
  <div class="callback-page">
    <div class="callback-box">
      <p class="page-eyebrow">OAUTH · AUTHENTICATION</p>
      <h1>正在完成身份验证</h1>
      <p>正在与 Gitee 确认账号信息，请稍候...</p>
    </div>
  </div>
</template>

<script setup>
import { getCurrentInstance, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import request from '@/utils/request'
import { useUserStore } from '@/store/user'
import { usePosts } from '@/composables/usePosts'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const { loadNavTree } = usePosts()
const { proxy } = getCurrentInstance()

onMounted(async () => {
  const code = String(route.query.code || '').trim()
  if (!code) {
    proxy?.$toast?.add('登录失败：未获取到授权 code', 'error')
    router.replace('/')
    return
  }

  try {
    const res = await request.post('/auth/gitee', { code })
    userStore.login(res.token, res.user)
    await loadNavTree(true)
    proxy?.$toast?.add('登录成功', 'success')
  } catch (error) {
    console.error(error)
    if (!error?.response) {
      proxy?.$toast?.add('登录失败，请稍后重试', 'error')
    }
  } finally {
    router.replace('/')
  }
})
</script>

<style scoped>
.callback-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px;
  background: var(--c-bg);
}

.callback-box {
  max-width: 400px;
  text-align: center;
}

.callback-box h1 {
  font-family: var(--font-serif);
  font-size: 26px;
  font-weight: 500;
  color: var(--c-text);
  margin-bottom: 10px;
}

.callback-box p {
  font-size: 14px;
  color: var(--c-text-2);
}
</style>
