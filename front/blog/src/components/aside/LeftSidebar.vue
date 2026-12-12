<template>
  <aside class="editorial-rail">
    <!-- Author Profile -->
    <section class="rail-block">
      <div class="author-row">
        <img :src="avatarUrl" alt="BigSmartie" class="author-avatar" />
        <div>
          <h2 class="author-name">{{ displayName }}</h2>
          <p class="author-role">Go · Vue · 系统设计与随笔</p>
        </div>
      </div>

      <p class="author-bio">
        记录后端架构、前端细节与长期阅读笔记，用清晰的结构对抗遗忘。
      </p>

      <div class="author-links mono-num">
        <a href="https://github.com/BigSmartie" target="_blank" rel="noopener noreferrer">
          GitHub ↗
        </a>
        <button v-if="contactEmail" type="button" @click="copyEmail">Email</button>
        <button v-if="wechatQrUrl" type="button" @click="showWechatQr = !showWechatQr">
          {{ showWechatQr ? '收起微信' : 'WeChat' }}
        </button>
      </div>

      <Transition name="fade">
        <div v-if="showWechatQr && wechatQrUrl" class="wechat-box">
          <img :src="wechatQrUrl" alt="微信二维码" />
          <span>微信扫码交流</span>
        </div>
      </Transition>
    </section>

    <!-- Announcement / Marginalia from `home` node -->
    <section v-if="announcementHtml || announcementText" class="rail-block rail-note">
      <div class="rail-head">
        <span class="rail-eyebrow">NOTE</span>
        <router-link
          v-if="userStore.isGod && homeAnnouncementNode"
          to="/admin/editor/home"
          class="rail-edit"
        >
          编辑
        </router-link>
      </div>
      <div v-if="announcementHtml" class="rail-note__body" v-html="announcementHtml"></div>
      <p v-else class="rail-note__plain">{{ announcementText }}</p>
    </section>

    <!-- Minimalist Audio Strip -->
    <MusicVinylCard />

    <!-- Compact Columns Index -->
    <section v-if="topCategories.length" class="rail-block">
      <div class="rail-head">
        <span class="rail-eyebrow">COLUMNS</span>
        <router-link to="/categories" class="rail-more">全部 →</router-link>
      </div>
      <ul class="cat-index">
        <li v-for="cat in topCategories.slice(0, 6)" :key="cat.id">
          <router-link :to="`/n/${cat.slug}`" class="cat-index__link">
            <span>{{ cat.title }}</span>
            <span class="mono-num">{{ String(cat.articleCount).padStart(2, '0') }}</span>
          </router-link>
        </li>
      </ul>
    </section>
  </aside>
</template>

<script setup>
import { computed, getCurrentInstance, onMounted, ref } from 'vue'
import MusicVinylCard from '@/components/aside/MusicVinylCard.vue'
import { getNodeDetail } from '@/api/node'
import { renderMarkdown } from '@/utils/markdown'
import { usePosts } from '@/composables/usePosts'
import { useUserStore } from '@/store/user'
import { extractExcerpt } from '@/utils/content'

const { proxy } = getCurrentInstance()
const userStore = useUserStore()
const { topCategories, homeAnnouncementNode } = usePosts()

const showWechatQr = ref(false)
const announcementHtml = ref('')

const displayName = computed(() => {
  return userStore.userInfo?.nickname || userStore.userInfo?.username || 'BigSmartie'
})

const avatarUrl = computed(() => {
  return userStore.userInfo?.avatar || '/favicon.png'
})

const announcementText = computed(() => {
  if (!homeAnnouncementNode.value) return ''
  return extractExcerpt(homeAnnouncementNode.value, 140)
})

const contactEmail = (import.meta.env.VITE_CONTACT_EMAIL || '').trim()
const wechatQrUrl = (import.meta.env.VITE_WECHAT_QR_URL || '').trim()

async function copyEmail() {
  if (!contactEmail) return
  try {
    await navigator.clipboard.writeText(contactEmail)
    proxy?.$toast?.add('邮箱已复制到剪贴板', 'success')
  } catch {
    proxy?.$toast?.add(contactEmail, 'info')
  }
}

onMounted(async () => {
  try {
    const homeDetail = await getNodeDetail('home')
    if (homeDetail?.content?.trim()) {
      announcementHtml.value = renderMarkdown(homeDetail.content)
    }
  } catch {}
})
</script>

<style scoped>
.editorial-rail {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.rail-block {
  padding-top: 20px;
  border-top: 1px solid var(--c-border);
}

.rail-block:first-child {
  padding-top: 0;
  border-top: none;
}

.author-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.author-avatar {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  object-fit: cover;
  border: 1px solid var(--c-border);
  flex-shrink: 0;
}

.author-name {
  font-family: var(--font-serif);
  font-size: 18px;
  font-weight: 500;
  line-height: 1.2;
  color: var(--c-text);
}

.author-role {
  margin-top: 2px;
  font-size: 12px;
  color: var(--c-text-3);
}

.author-bio {
  margin-top: 12px;
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--c-text-2);
}

.author-links {
  margin-top: 12px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  font-size: 12px;
  color: var(--c-text-3);
}

.author-links a,
.author-links button {
  transition: color var(--dur-fast);
}

.author-links a:hover,
.author-links button:hover {
  color: var(--c-accent);
}

.wechat-box {
  margin-top: 14px;
  padding: 12px;
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--c-surface);
  text-align: center;
}

.wechat-box img {
  width: 140px;
  height: 140px;
  margin: 0 auto 6px;
  border-radius: var(--r-xs);
  object-fit: cover;
}

.wechat-box span {
  font-size: 11.5px;
  color: var(--c-text-3);
}

.rail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.rail-eyebrow {
  font-family: var(--font-mono);
  font-size: 10.5px;
  letter-spacing: 0.14em;
  color: var(--c-text-3);
}

.rail-edit,
.rail-more {
  font-size: 12px;
  color: var(--c-text-3);
  transition: color var(--dur-fast);
}

.rail-edit:hover,
.rail-more:hover {
  color: var(--c-accent);
}

.rail-note__body,
.rail-note__plain {
  font-size: 13px;
  line-height: 1.72;
  color: var(--c-text-2);
  word-break: break-word;
}

.rail-note__body :deep(h1),
.rail-note__body :deep(h2),
.rail-note__body :deep(h3) {
  font-family: var(--font-serif);
  font-size: 14px;
  font-weight: 500;
  color: var(--c-text);
  margin: 8px 0 4px;
}

.rail-note__body :deep(p) {
  margin: 4px 0;
}

.rail-note__body :deep(.md-anchor) {
  display: none;
}

.cat-index {
  list-style: none;
}

.cat-index__link {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  padding: 7px 0;
  border-bottom: 1px solid var(--c-border-soft);
  font-size: 13.5px;
  color: var(--c-text-2);
  transition: color var(--dur-fast);
}

.cat-index li:last-child .cat-index__link {
  border-bottom: none;
}

.cat-index__link:hover {
  color: var(--c-accent);
}

.cat-index__link .mono-num {
  font-size: 11.5px;
  color: var(--c-text-3);
}
</style>
