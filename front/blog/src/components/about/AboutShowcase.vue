<template>
  <div class="about-showcase">
    <!-- Bento Grid: Profile + Tech Stack + Live Stats + Tide Fortune -->
    <div class="bento-grid">
      <!-- Card 1: Intro & Tags -->
      <section class="bento-card bento-card--wide">
        <div class="bento-kicker">✦ ABOUT ME</div>
        <div class="bento-profile">
          <img src="/favicon.png" alt="BigSmartie" class="bento-avatar" />
          <div>
            <h2>你好，我是 BigSmartie</h2>
            <p class="bento-sub">一名热爱后端工程与前端交互美学的全栈探索者 · 长期主义践行者</p>
          </div>
        </div>
        <p class="bento-bio">
          喜欢把复杂问题拆解成清晰的结构——就像这个博客背后的「万物皆节点」树状数据模型，
          和眼前这片随时间涨落的潮汐海岸。这里记录我的技术实践、读书随笔与偶尔的奇思妙想。
        </p>
        <div class="tag-cloud">
          <span class="t-pill">🐹 Go / Gin / GORM</span>
          <span class="t-pill">💚 Vue 3 / Vite</span>
          <span class="t-pill">🐬 MySQL</span>
          <span class="t-pill">🌊 交互动效控</span>
          <span class="t-pill">📚 长期主义</span>
        </div>
      </section>

      <!-- Card 2: Live Tide Metrics -->
      <section class="bento-card bento-card--ocean">
        <div class="bento-kicker bento-kicker--light">🌊 站点航行志</div>
        <div class="ocean-stats">
          <div>
            <strong>{{ stats.postCount }}</strong>
            <span>已发布文章</span>
          </div>
          <div>
            <strong>{{ stats.categoryCount }}</strong>
            <span>知识专栏</span>
          </div>
          <div>
            <strong>{{ formattedWords }}</strong>
            <span>累计字数</span>
          </div>
          <div>
            <strong>{{ stats.totalViews }}</strong>
            <span>累计阅读</span>
          </div>
        </div>
      </section>

      <!-- Card 3: Interactive Tide Fortune Card -->
      <section class="bento-card">
        <div class="bento-kicker">🐚 今日潮汐签</div>
        <div class="fortune-box">
          <Transition name="flip-up" mode="out-in">
            <div :key="fortuneIdx" class="fortune-content">
              <span class="fortune-badge">{{ currentFortune.tag }}</span>
              <p class="fortune-quote">“{{ currentFortune.quote }}”</p>
            </div>
          </Transition>
        </div>
        <div class="fortune-actions">
          <button type="button" class="k-btn" @click="nextFortune">🎲 再抽一签</button>
          <button type="button" class="k-btn k-btn--primary" @click="openRandomPost">
            🍾 捡漂流瓶
          </button>
        </div>
      </section>

      <!-- Card 4: Tech Stack Proficiency -->
      <section class="bento-card">
        <div class="bento-kicker">🛠 技术雷达</div>
        <div class="skill-bars">
          <div v-for="sk in skills" :key="sk.name" class="skill-row">
            <div class="skill-row__hd">
              <span>{{ sk.name }}</span>
              <small>{{ sk.level }}%</small>
            </div>
            <div class="skill-track">
              <div class="skill-fill" :style="{ width: `${sk.level}%`, background: sk.color }"></div>
            </div>
          </div>
        </div>
      </section>

      <!-- Card 5: Contact Info & Live Site Uptime (fills the right side of Tech Radar!) -->
      <section class="bento-card">
        <div class="bento-kicker">📮 联系我 &amp; 建站时长</div>

        <div class="contact-list">
          <button
            v-if="contactEmail"
            type="button"
            class="contact-item"
            @click="copyText(contactEmail, '邮箱')"
          >
            <span class="contact-label">✉ 电子邮箱</span>
            <span class="contact-val">{{ contactEmail }}</span>
          </button>

          <button
            v-if="contactPhone"
            type="button"
            class="contact-item"
            @click="copyText(contactPhoneCopy, '手机号')"
          >
            <span class="contact-label">📱 手机 / 电话</span>
            <span class="contact-val">{{ contactPhone }}</span>
          </button>

          <a
            href="https://github.com/BigSmartie"
            target="_blank"
            rel="noopener noreferrer"
            class="contact-item"
          >
            <span class="contact-label">🐙 GitHub</span>
            <span class="contact-val">github.com/BigSmartie ↗</span>
          </a>
        </div>

        <div class="uptime-box">
          <span class="uptime-box__label">🏠 建站于 2026-01-24 · 已稳定运行</span>
          <strong class="uptime-box__clock">{{ liveUptime }}</strong>
        </div>
      </section>
    </div>

    <!-- Site Evolution Timeline -->
    <section class="timeline-card">
      <div class="section-divider" style="margin-top: 4px">
        <span class="section-divider__ornament">✦</span>
        <span>建站里程碑</span>
        <span class="section-divider__ornament">✦</span>
      </div>

      <ol class="about-timeline">
        <li v-for="item in milestones" :key="item.date" class="tl-item">
          <span class="tl-dot"></span>
          <time class="tl-date">{{ item.date }}</time>
          <div class="tl-body">
            <strong>{{ item.title }}</strong>
            <p>{{ item.desc }}</p>
          </div>
        </li>
      </ol>
    </section>
  </div>
</template>

<script setup>
import { computed, getCurrentInstance, onMounted, onUnmounted, ref } from 'vue'
import { usePosts } from '@/composables/usePosts'
import { useFunPrefs } from '@/composables/useFunPrefs'

const { proxy } = getCurrentInstance()
const { stats, pickRandomPost } = usePosts()
const { driftBottleTarget } = useFunPrefs()

const contactEmail = (import.meta.env.VITE_CONTACT_EMAIL || '').trim()
const contactPhone = (import.meta.env.VITE_CONTACT_PHONE || '').trim()
const contactPhoneCopy = (contactPhone.split('/')[0] || '').trim()

const launchTimestamp = new Date('2026-01-24T00:00:00+08:00').getTime()
const runDays = ref(1)
const liveUptime = ref('')
let clockTimer = null

function tickUptime() {
  const diffSec = Math.max(0, Math.floor((Date.now() - launchTimestamp) / 1000))
  const d = Math.floor(diffSec / 86400)
  const h = Math.floor((diffSec % 86400) / 3600)
  const m = Math.floor((diffSec % 3600) / 60)
  const s = diffSec % 60
  runDays.value = Math.max(1, d)
  liveUptime.value = `${d} 天 ${String(h).padStart(2, '0')} 时 ${String(m).padStart(2, '0')} 分 ${String(s).padStart(2, '0')} 秒`
}

async function copyText(val, label) {
  try {
    await navigator.clipboard.writeText(val)
    proxy?.$toast?.add(`${label}已复制：${val}`, 'success')
  } catch {
    proxy?.$toast?.add(`${label}：${val}`, 'info')
  }
}

onMounted(() => {
  tickUptime()
  clockTimer = window.setInterval(tickUptime, 1000)
})

onUnmounted(() => {
  if (clockTimer) window.clearInterval(clockTimer)
})

const formattedWords = computed(() => {
  const w = stats.value.totalWords || 0
  return w >= 1000 ? `${(w / 1000).toFixed(1)}k` : String(w)
})

const fortunes = [
  { tag: '大吉 · 顺流', quote: '代码一次编译通过，灵感像涨潮一样源源不断。' },
  { tag: '中吉 · 拾贝', quote: '今天适合把搁置已久的小想法写成一篇短笔记。' },
  { tag: '小吉 · 微风', quote: '慢一点没关系，长期主义看的是几年后的复利。' },
  { tag: '上签 · 破浪', quote: '遇到棘手的 Bug 时，去倒杯水再回来往往一眼看穿。' },
  { tag: '吉 · 晴海', quote: '保持好奇心，每一行手写的样式都有它的温度。' },
]
const fortuneIdx = ref(Math.floor(Math.random() * fortunes.length))
const currentFortune = computed(() => fortunes[fortuneIdx.value % fortunes.length])

function nextFortune() {
  fortuneIdx.value = (fortuneIdx.value + 1) % fortunes.length
}

function openRandomPost() {
  const picked = pickRandomPost()
  if (picked) driftBottleTarget.value = picked
}

const skills = [
  { name: 'Go / Gin / GORM', level: 88, color: 'var(--c-sea)' },
  { name: 'Vue 3 / JavaScript / CSS', level: 85, color: 'var(--c-primary)' },
  { name: 'MySQL / 数据库设计', level: 80, color: '#4c8bf5' },
  { name: 'Linux / 容器与部署', level: 74, color: '#d98c3f' },
]

const milestones = [
  {
    date: '2026-01',
    title: '🌊 确定「万物皆节点」极简内核',
    desc: '用单张 nodes 树状表统一文章、专栏与特殊路由，前台即后台（God Mode）。',
  },
  {
    date: '2026-04',
    title: '🔐 接入 Gitee OAuth 与 Markdown 工作流',
    desc: '打通文档导入、图片上传、代码块高亮与 KaTeX 公式渲染。',
  },
  {
    date: '2026-12',
    title: '🐚 重构为「潮汐与沙滩」Koharu 叙事架构',
    desc: '收敛首屏、加入左侧多标签边栏、斜切卡片与暗色深海主题。',
  },
]
</script>

<style scoped>
.about-showcase {
  display: flex;
  flex-direction: column;
  gap: 22px;
}

.bento-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.bento-card {
  padding: 20px 22px;
  border-radius: var(--r-md);
  background: var(--c-bg);
  border: 1px solid var(--c-border);
  display: flex;
  flex-direction: column;
  gap: 12px;
  transition: border-color var(--dur-fast), transform var(--dur-fast);
}

.bento-card:hover {
  border-color: var(--c-primary);
  transform: translateY(-2px);
}

.bento-card--wide {
  grid-column: span 2;
}

.bento-card--ocean {
  background: linear-gradient(135deg, #1d5864 0%, #2f8f9d 100%);
  border-color: transparent;
  color: #fff;
}

.bento-kicker {
  font-size: 11.5px;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: var(--c-primary);
}

.bento-kicker--light {
  color: rgba(255, 255, 255, 0.85);
}

.bento-profile {
  display: flex;
  align-items: center;
  gap: 14px;
}

.bento-avatar {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  border: 2px solid var(--c-primary);
  padding: 2px;
  background: var(--c-card);
  object-fit: cover;
}

.bento-profile h2 {
  font-size: 20px;
  font-weight: 800;
}

.bento-sub {
  font-size: 13px;
  color: var(--c-text-2);
  margin-top: 2px;
}

.bento-bio {
  font-size: 14px;
  line-height: 1.75;
  color: var(--c-text-2);
}

.tag-cloud {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.t-pill {
  padding: 4px 12px;
  border-radius: var(--r-full);
  background: var(--c-card);
  border: 1px solid var(--c-border);
  font-size: 12.5px;
  font-weight: 600;
  color: var(--c-text-2);
}

/* Ocean Stats */
.ocean-stats {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  margin: 4px 0;
}

.ocean-stats strong {
  display: block;
  font-family: var(--font-mono);
  font-size: 24px;
  font-weight: 800;
  line-height: 1.1;
}

.ocean-stats span {
  font-size: 12px;
  opacity: 0.82;
}

.ocean-days {
  margin-top: auto;
  font-size: 12.5px;
  opacity: 0.9;
}

/* Fortune */
.fortune-box {
  flex: 1;
  min-height: 76px;
  display: flex;
  align-items: center;
}

.fortune-badge {
  display: inline-block;
  padding: 2px 10px;
  border-radius: var(--r-full);
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-size: 11.5px;
  font-weight: 700;
  margin-bottom: 6px;
}

.fortune-quote {
  font-size: 14px;
  line-height: 1.65;
  color: var(--c-text);
}

.fortune-actions {
  display: flex;
  gap: 8px;
}

/* Skill Bars */
.skill-bars {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.skill-row__hd {
  display: flex;
  justify-content: space-between;
  font-size: 12.5px;
  font-weight: 600;
  margin-bottom: 4px;
}

.skill-row__hd small {
  font-family: var(--font-mono);
  color: var(--c-text-3);
}

.skill-track {
  height: 7px;
  border-radius: var(--r-full);
  background: var(--c-bg-soft);
  overflow: hidden;
}

.skill-fill {
  height: 100%;
  border-radius: var(--r-full);
  transition: width 0.8s var(--ease-out);
}

/* Contact & Live Uptime */
.contact-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.contact-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 7px 11px;
  border-radius: var(--r-sm);
  background: var(--c-card);
  border: 1px solid var(--c-border-soft);
  font-size: 12.5px;
  text-align: left;
  transition: border-color var(--dur-fast), background-color var(--dur-fast);
}

.contact-item:hover {
  border-color: var(--c-primary);
  background: var(--c-primary-soft);
}

.contact-label {
  font-weight: 700;
  color: var(--c-text-2);
  flex-shrink: 0;
}

.contact-val {
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: var(--c-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.uptime-box {
  margin-top: auto;
  padding: 10px 12px;
  border-radius: var(--r-sm);
  background: var(--c-bg-soft);
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.uptime-box__label {
  font-size: 11.5px;
  color: var(--c-text-3);
}

.uptime-box__clock {
  font-family: var(--font-mono);
  font-size: 14px;
  font-weight: 800;
  color: var(--c-sea);
}

/* Timeline */
.timeline-card {
  padding: 16px 22px 22px;
  border-radius: var(--r-md);
  background: var(--c-bg);
  border: 1px solid var(--c-border);
}

.about-timeline {
  position: relative;
  list-style: none;
  padding-left: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.about-timeline::before {
  content: '';
  position: absolute;
  left: 5px;
  top: 6px;
  bottom: 6px;
  width: 2px;
  background: var(--c-border);
}

.tl-item {
  position: relative;
  display: flex;
  gap: 14px;
  align-items: flex-start;
}

.tl-dot {
  position: absolute;
  left: -19px;
  top: 6px;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--c-primary);
  box-shadow: 0 0 0 3px var(--c-primary-soft);
}

.tl-date {
  font-family: var(--font-mono);
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-primary);
  padding-top: 2px;
  flex-shrink: 0;
}

.tl-body strong {
  display: block;
  font-size: 14.5px;
  margin-bottom: 2px;
}

.tl-body p {
  font-size: 13px;
  color: var(--c-text-2);
  line-height: 1.6;
}

.flip-up-enter-active,
.flip-up-leave-active {
  transition: opacity 0.2s, transform 0.2s var(--ease-out);
}
.flip-up-enter-from {
  opacity: 0;
  transform: translateY(8px);
}
.flip-up-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

@media (max-width: 700px) {
  .bento-grid {
    grid-template-columns: 1fr;
  }
  .bento-card--wide {
    grid-column: span 1;
  }
}
</style>
