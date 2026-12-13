<template>
  <div class="about-editorial">
    <!-- Narrative Introduction (Editable via `about` node) -->
    <section class="about-intro">
      <img src="/favicon.png" alt="BigSmartie" class="about-avatar" />
      <div
        v-if="parsed.introHtml"
        class="about-intro__body about-intro__md"
        v-html="parsed.introHtml"
      ></div>
      <div v-else class="about-intro__body">
        <p>
          你好，我是 <strong>BigSmartie</strong>。一名关注后端工程架构与前端细节质感的全栈开发者。
        </p>
        <p>
          我倾向于把复杂系统拆解成克制而清晰的结构——正如这个博客底层的「万物皆节点」树状模型。这里记录我的工程实践、系统阅读笔记与一些长期思考。
        </p>
      </div>
    </section>

    <!-- Quiet Site Ledger -->
    <section class="about-block">
      <div class="section-label">
        <span class="section-label__title">LEDGER · 站点数据</span>
        <span class="section-label__meta">始于 2026-01-24</span>
      </div>

      <dl class="ledger-grid mono-num">
        <div>
          <dt>已发布文章</dt>
          <dd>{{ stats.postCount }}</dd>
        </div>
        <div>
          <dt>主题专栏</dt>
          <dd>{{ stats.categoryCount }}</dd>
        </div>
        <div>
          <dt>累计字数</dt>
          <dd>{{ formattedWords }}</dd>
        </div>
        <div>
          <dt>稳定运行</dt>
          <dd>{{ runDays }} 天</dd>
        </div>
      </dl>
    </section>

    <!-- Focus Areas (Editable via `## 关注领域`) -->
    <section v-if="displayFocusAreas.length" class="about-block">
      <div class="section-label">
        <span class="section-label__title">CRAFT · 关注领域</span>
      </div>

      <dl class="craft-list">
        <div v-for="area in displayFocusAreas" :key="area.name" class="craft-row">
          <dt>{{ area.name }}</dt>
          <dd>{{ area.detail }}</dd>
        </div>
      </dl>
    </section>

    <!-- Contact Directory -->
    <section class="about-block">
      <div class="section-label">
        <span class="section-label__title">CONTACT · 联系与交流</span>
      </div>

      <div class="contact-rows">
        <button
          v-if="contactEmail"
          type="button"
          class="contact-row"
          @click="copyText(contactEmail, '邮箱')"
        >
          <span class="contact-key">电子邮箱</span>
          <span class="contact-val mono-num">{{ contactEmail }}</span>
          <span class="contact-act">复制</span>
        </button>

        <button
          v-if="contactPhone"
          type="button"
          class="contact-row"
          @click="copyText(contactPhoneCopy, '电话')"
        >
          <span class="contact-key">联系电话</span>
          <span class="contact-val mono-num">{{ contactPhone }}</span>
          <span class="contact-act">复制</span>
        </button>

        <a
          href="https://github.com/BigSmartie"
          target="_blank"
          rel="noopener noreferrer"
          class="contact-row"
        >
          <span class="contact-key">GitHub</span>
          <span class="contact-val mono-num">github.com/BigSmartie</span>
          <span class="contact-act">访问 ↗</span>
        </a>
      </div>
    </section>

    <!-- Site Evolution Notes (Editable via `## 站点演变`) -->
    <section v-if="displayMilestones.length" class="about-block">
      <div class="section-label">
        <span class="section-label__title">CHANGELOG · 站点演变</span>
      </div>

      <ol class="milestone-list">
        <li v-for="item in displayMilestones" :key="`${item.date}-${item.title}`" class="ms-row">
          <time class="ms-date mono-num">{{ item.date }}</time>
          <div class="ms-body">
            <strong>{{ item.title }}</strong>
            <p>{{ item.desc }}</p>
          </div>
        </li>
      </ol>
    </section>

    <!-- Any Extra Custom Sections in `about` node -->
    <section v-if="parsed.extraHtml" class="about-block">
      <div class="section-label">
        <span class="section-label__title">NOTES · 更多自述</span>
      </div>
      <div class="md-prose" v-html="parsed.extraHtml"></div>
    </section>
  </div>
</template>

<script setup>
import { computed, getCurrentInstance } from 'vue'
import { usePosts } from '@/composables/usePosts'
import { renderMarkdown } from '@/utils/markdown'

const props = defineProps({
  node: {
    type: Object,
    default: null,
  },
})

const { proxy } = getCurrentInstance()
const { stats } = usePosts()

const contactEmail = (import.meta.env.VITE_CONTACT_EMAIL || '').trim()
const contactPhone = (import.meta.env.VITE_CONTACT_PHONE || '').trim()
const contactPhoneCopy = (contactPhone.split('/')[0] || '').trim()

const launchTimestamp = new Date('2026-01-24T00:00:00+08:00').getTime()
const runDays = computed(() => {
  return Math.max(1, Math.floor((Date.now() - launchTimestamp) / 86_400_000))
})

const formattedWords = computed(() => {
  const w = stats.value.totalWords || 0
  return w >= 1000 ? `${(w / 1000).toFixed(1)}k` : String(w)
})

async function copyText(val, label) {
  try {
    await navigator.clipboard.writeText(val)
    proxy?.$toast?.add(`${label}已复制`, 'success')
  } catch {
    proxy?.$toast?.add(`${label}：${val}`, 'info')
  }
}

const DEFAULT_FOCUS_AREAS = [
  {
    name: '后端架构',
    detail: 'Go、Gin、GORM、高并发服务设计与接口契约建模',
  },
  {
    name: '前端界面',
    detail: 'Vue 3、Vite、排版系统与克制的阅读交互体验',
  },
  {
    name: '数据与存储',
    detail: 'MySQL 索引优化、树状内容模型与缓存策略',
  },
  {
    name: '工程与部署',
    detail: 'Linux 服务运维、自动化 CI/CD 流水线与可观测性',
  },
]

const DEFAULT_MILESTONES = [
  {
    date: '2026-01',
    title: '确立「万物皆节点」单表内核',
    desc: '以单一树状 nodes 表统一管理文章、专栏与独立页面，实现前台即后台的轻量写作流。',
  },
  {
    date: '2026-04',
    title: '完善写作与阅读工作流',
    desc: '接入 Gitee OAuth、文档导入、图片上传、代码高亮与 KaTeX 数学公式渲染。',
  },
  {
    date: '2026-12',
    title: '重构为静奢流光与书房排版体系',
    desc: '引入十色按日轮换 WebGL 流动光幕、霞鹜文楷排版与个人门厅架构。',
  },
]

function parseAboutContent(md = '') {
  const trimmed = md.trim()
  if (!trimmed) {
    return { introHtml: '', focusAreas: [], milestones: [], extraHtml: '' }
  }

  const lines = trimmed.split(/\r?\n/)
  let section = 'intro'
  const introLines = []
  const extraLines = []
  const focusAreas = []
  const milestones = []

  for (const rawLine of lines) {
    const line = rawLine.trim()
    if (/^#{1,3}\s+/.test(line)) {
      const heading = line.replace(/^#{1,3}\s+/, '').toLowerCase()
      if (heading.includes('简介') || heading.includes('关于') || heading.includes('intro') || heading.includes('bio')) {
        section = 'intro'
        continue
      }
      if (heading.includes('关注') || heading.includes('领域') || heading.includes('技术') || heading.includes('craft')) {
        section = 'craft'
        continue
      }
      if (heading.includes('演变') || heading.includes('里程') || heading.includes('记录') || heading.includes('changelog')) {
        section = 'changelog'
        continue
      }
      section = 'extra'
      extraLines.push(rawLine)
      continue
    }

    if (section === 'intro') {
      introLines.push(rawLine)
    } else if (section === 'craft') {
      if (/^[-*]\s+/.test(line)) {
        const parts = line
          .replace(/^[-*]\s+/, '')
          .split('|')
          .map((s) => s.trim())
          .filter(Boolean)
        if (parts.length >= 2) {
          focusAreas.push({ name: parts[0], detail: parts.slice(1).join(' · ') })
        }
      }
    } else if (section === 'changelog') {
      if (/^[-*]\s+/.test(line)) {
        const parts = line
          .replace(/^[-*]\s+/, '')
          .split('|')
          .map((s) => s.trim())
          .filter(Boolean)
        if (parts.length >= 2) {
          milestones.push({
            date: parts[0],
            title: parts[1],
            desc: parts.slice(2).join(' · '),
          })
        }
      }
    } else {
      extraLines.push(rawLine)
    }
  }

  const introMd = introLines.join('\n').trim()
  const extraMd = extraLines.join('\n').trim()

  return {
    introHtml: introMd ? renderMarkdown(introMd) : '',
    focusAreas,
    milestones,
    extraHtml: extraMd ? renderMarkdown(extraMd) : '',
  }
}

const parsed = computed(() => parseAboutContent(props.node?.content || ''))

const displayFocusAreas = computed(() => {
  return parsed.value.focusAreas.length ? parsed.value.focusAreas : DEFAULT_FOCUS_AREAS
})

const displayMilestones = computed(() => {
  return parsed.value.milestones.length ? parsed.value.milestones : DEFAULT_MILESTONES
})
</script>

<style scoped>
.about-editorial {
  display: flex;
  flex-direction: column;
  gap: 48px;
}

.about-intro {
  display: flex;
  align-items: flex-start;
  gap: 24px;
}

.about-avatar {
  width: 68px;
  height: 68px;
  border-radius: 50%;
  object-fit: cover;
  border: 1px solid var(--c-border);
  flex-shrink: 0;
  margin-top: 4px;
}

.about-intro__body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  font-size: 15.5px;
  line-height: 1.85;
  color: var(--c-text-2);
}

.about-intro__body strong,
.about-intro__md :deep(strong) {
  color: var(--c-text);
  font-weight: 600;
}

.about-intro__md :deep(p) {
  margin: 0;
}

.about-intro__md :deep(a) {
  color: var(--c-accent);
  text-decoration: underline;
  text-decoration-color: var(--c-accent-border);
  text-underline-offset: 3px;
}

/* Ledger */
.ledger-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 20px;
  padding: 20px 0;
  border-bottom: 1px solid var(--c-border-soft);
}

.ledger-grid dt {
  font-family: var(--font-body);
  font-size: 12px;
  color: var(--c-text-3);
  margin-bottom: 4px;
}

.ledger-grid dd {
  font-size: 24px;
  color: var(--c-text);
}

/* Craft List */
.craft-list {
  display: flex;
  flex-direction: column;
}

.craft-row {
  display: grid;
  grid-template-columns: 120px minmax(0, 1fr);
  gap: 16px;
  padding: 13px 0;
  border-bottom: 1px solid var(--c-border-soft);
  font-size: 14.5px;
}

.craft-row dt {
  font-weight: 500;
  color: var(--c-text);
}

.craft-row dd {
  color: var(--c-text-2);
}

/* Contact */
.contact-rows {
  display: flex;
  flex-direction: column;
}

.contact-row {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 13px 0;
  border-bottom: 1px solid var(--c-border-soft);
  text-align: left;
  transition: color var(--dur-fast);
}

.contact-key {
  width: 104px;
  flex-shrink: 0;
  font-size: 14px;
  color: var(--c-text);
}

.contact-val {
  flex: 1;
  min-width: 0;
  font-size: 13px;
  color: var(--c-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.contact-act {
  font-size: 12px;
  color: var(--c-text-3);
  flex-shrink: 0;
  transition: color var(--dur-fast);
}

.contact-row:hover .contact-val,
.contact-row:hover .contact-act {
  color: var(--c-accent);
}

/* Milestones */
.milestone-list {
  list-style: none;
}

.ms-row {
  display: grid;
  grid-template-columns: 100px minmax(0, 1fr);
  gap: 20px;
  padding: 16px 0;
  border-bottom: 1px solid var(--c-border-soft);
}

.ms-date {
  font-size: 12.5px;
  color: var(--c-text-3);
  padding-top: 2px;
}

.ms-body strong {
  display: block;
  font-family: var(--font-serif);
  font-size: 16.5px;
  font-weight: 500;
  color: var(--c-text);
  margin-bottom: 4px;
}

.ms-body p {
  font-size: 14px;
  line-height: 1.7;
  color: var(--c-text-2);
}

@media (max-width: 640px) {
  .about-intro {
    flex-direction: column;
    gap: 16px;
  }

  .ledger-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .craft-row,
  .ms-row {
    grid-template-columns: 1fr;
    gap: 4px;
  }

  .contact-key {
    width: 76px;
  }
}
</style>
