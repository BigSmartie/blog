<template>
  <div class="comment-section">
    <div class="comment-head">
      <h3>💬 评论交流</h3>
      <span class="comment-count">{{ list.length }} 条留言</span>
    </div>

    <div id="comment-form-anchor" class="comment-editor-wrap">
      <div v-if="!userStore.isLoggedIn" class="guest-prompt">
        <p>喜欢这篇文章的话，登录后留下你的想法吧（支持 Markdown 语法）🐚</p>
        <a :href="giteeAuthUrl" class="k-btn k-btn--primary">使用 Gitee 登录留言</a>
      </div>

      <div v-else class="comment-form" :class="{ 'is-replying': !!replyTo }">
        <div class="comment-form__tabs">
          <button
            type="button"
            class="c-tab"
            :class="{ 'is-active': activeTab === 'write' }"
            @click="activeTab = 'write'"
          >
            撰写
          </button>
          <button
            type="button"
            class="c-tab"
            :class="{ 'is-active': activeTab === 'preview' }"
            @click="activeTab = 'preview'"
          >
            预览
          </button>

          <span class="char-counter" :class="{ 'is-near': content.length > 1800 }">
            {{ content.length }} / 2000
          </span>
        </div>

        <div v-if="replyTo" class="reply-banner">
          <div class="reply-banner__info">
            <span>正在回复</span>
            <strong>@{{ replyTo.user?.nickname }}</strong>
            <small>{{ replySummary }}</small>
          </div>
          <button type="button" class="reply-banner__cancel" @click="cancelReply">取消回复</button>
        </div>

        <div v-show="activeTab === 'write'" class="comment-form__body">
          <textarea
            ref="commentInput"
            v-model="content"
            maxlength="2000"
            :placeholder="placeholderText"
            @keydown.esc="cancelReply"
          ></textarea>

          <div class="comment-form__ft">
            <span class="md-hint">支持 Markdown 排版 · 友善交流</span>
            <button
              type="button"
              class="k-btn k-btn--primary"
              :disabled="submitting || !trimmedContent"
              @click="handleSubmit"
            >
              {{ submitting ? '投递中...' : '发布评论 ✈' }}
            </button>
          </div>
        </div>

        <div
          v-show="activeTab === 'preview'"
          class="comment-preview md-prose"
          v-html="previewContent"
        ></div>
      </div>
    </div>

    <div v-if="!list.length" class="comment-empty">
      <span>🐚</span>
      <p>沙滩上还没有脚印，来写下第一条评论吧～</p>
    </div>

    <TransitionGroup v-else name="comment-anim" tag="div" class="comment-list">
      <CommentItem
        v-for="item in commentTree"
        :key="item.id"
        :item="item"
        :is-god="userStore.isGod"
        @reply="handleReply"
        @delete="handleDelete"
      />
    </TransitionGroup>
  </div>
</template>

<script setup>
import { computed, getCurrentInstance, nextTick, onMounted, ref, watch } from 'vue'
import { createComment, deleteComment, getComments } from '@/api/comment'
import CommentItem from './CommentItem.vue'
import { useUserStore } from '@/store/user'
import { getGiteeAuthUrl } from '@/utils/auth'
import { renderMarkdown } from '@/utils/markdown'

const props = defineProps({
  nodeId: {
    type: Number,
    required: true,
  },
  presetQuote: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['quote-consumed'])

const { proxy } = getCurrentInstance()
const userStore = useUserStore()

const list = ref([])
const content = ref('')
const submitting = ref(false)
const activeTab = ref('write')
const replyTo = ref(null)
const commentInput = ref(null)

const giteeAuthUrl = getGiteeAuthUrl()

const trimmedContent = computed(() => content.value.trim())
const replySummary = computed(() => {
  if (!replyTo.value?.content) return ''
  return `${replyTo.value.content.slice(0, 32)}...`
})
const placeholderText = computed(() => {
  return replyTo.value
    ? `回复 @${replyTo.value.user?.nickname}...`
    : '写下你的想法，支持 Markdown 代码块与引用...'
})
const previewContent = computed(() => {
  return trimmedContent.value ? renderMarkdown(trimmedContent.value) : '<p>暂无预览内容。</p>'
})

const buildFlatTree = (items) => {
  const roots = []
  const commentMap = {}

  items.forEach((item) => {
    commentMap[item.id] = {
      ...item,
      children: [],
    }
  })

  items.forEach((item) => {
    const current = commentMap[item.id]
    if (!current) return

    if (item.parent_id === 0 || !commentMap[item.parent_id]) {
      roots.push(current)
      return
    }

    let topParent = commentMap[item.parent_id]
    current.replyToUser = topParent.user?.nickname || ''

    while (topParent.parent_id !== 0 && commentMap[topParent.parent_id]) {
      topParent = commentMap[topParent.parent_id]
    }

    topParent.children.push(current)
  })

  roots.sort((a, b) => new Date(b.created_at) - new Date(a.created_at))
  roots.forEach((item) => {
    item.children.sort((a, b) => new Date(a.created_at) - new Date(b.created_at))
  })

  return roots
}

const commentTree = computed(() => buildFlatTree([...list.value]))

const loadList = async () => {
  if (!props.nodeId) return
  try {
    list.value = await getComments(props.nodeId)
  } catch (error) {
    console.error(error)
    proxy?.$toast?.add('加载评论失败', 'error')
  }
}

const handleReply = (comment) => {
  replyTo.value = comment
  activeTab.value = 'write'
  document.getElementById('comment-form-anchor')?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  nextTick(() => {
    commentInput.value?.focus()
  })
}

const cancelReply = () => {
  replyTo.value = null
}

const handleSubmit = async () => {
  if (!trimmedContent.value) return

  submitting.value = true
  try {
    await createComment({
      node_id: props.nodeId,
      parent_id: replyTo.value ? replyTo.value.id : 0,
      content: trimmedContent.value,
    })
    content.value = ''
    replyTo.value = null
    activeTab.value = 'write'
    proxy?.$toast?.add('评论发送成功 🐚', 'success')
    await loadList()
  } catch {
    proxy?.$toast?.add('评论发送失败', 'error')
  } finally {
    submitting.value = false
  }
}

const handleDelete = async (id) => {
  if (!window.confirm('确认删除这条评论吗？')) return
  try {
    await deleteComment(id)
    proxy?.$toast?.add('评论已删除', 'success')
    await loadList()
  } catch {
    proxy?.$toast?.add('删除失败', 'error')
  }
}

watch(
  () => props.presetQuote,
  (q) => {
    if (!q) return
    content.value = content.value ? `${content.value.trim()}\n\n${q}` : q
    activeTab.value = 'write'
    emit('quote-consumed')
    nextTick(() => commentInput.value?.focus())
  },
)

watch(() => props.nodeId, loadList)
onMounted(loadList)
</script>

<style scoped>
.comment-section {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.comment-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 12px;
  border-bottom: 1px dashed var(--c-border);
}

.comment-head h3 {
  font-size: 19px;
  font-weight: 800;
}

.comment-count {
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-text-3);
}

.guest-prompt {
  padding: 24px;
  border-radius: var(--r-md);
  background: var(--c-bg-soft);
  border: 1px dashed var(--c-border);
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: var(--c-text-2);
  font-size: 14px;
}

.comment-form {
  border-radius: var(--r-md);
  border: 1px solid var(--c-border);
  background: var(--c-bg-elevated);
  overflow: hidden;
  transition: border-color var(--dur-fast), box-shadow var(--dur-fast);
}

.comment-form:focus-within,
.comment-form.is-replying {
  border-color: var(--c-primary);
  box-shadow: 0 0 0 3px var(--c-primary-soft);
}

.comment-form__tabs {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  background: var(--c-bg-soft);
  border-bottom: 1px solid var(--c-border);
}

.c-tab {
  height: 28px;
  padding: 0 12px;
  border-radius: var(--r-full);
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-text-2);
}

.c-tab.is-active {
  background: var(--c-card);
  color: var(--c-primary);
  box-shadow: var(--shadow-card);
}

.char-counter {
  margin-left: auto;
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: var(--c-text-3);
}
.char-counter.is-near {
  color: var(--c-danger);
}

.reply-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 14px;
  background: var(--c-primary-soft);
  border-bottom: 1px solid var(--c-border);
  font-size: 12.5px;
}

.reply-banner__info {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.reply-banner__info strong {
  color: var(--c-primary);
}
.reply-banner__info small {
  color: var(--c-text-2);
}
.reply-banner__cancel {
  font-size: 12px;
  font-weight: 700;
  color: var(--c-text-2);
}
.reply-banner__cancel:hover {
  color: var(--c-danger);
}

.comment-form__body textarea {
  width: 100%;
  min-height: 128px;
  padding: 14px 16px;
  border: none;
  outline: none;
  resize: vertical;
  background: transparent;
  font-size: 14.5px;
  line-height: 1.75;
}

.comment-form__ft {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  background: var(--c-bg-soft);
  border-top: 1px solid var(--c-border);
}

.md-hint {
  font-size: 12px;
  color: var(--c-text-3);
}

.comment-preview {
  min-height: 128px;
  padding: 16px;
  font-size: 14.5px;
}

.comment-empty {
  padding: 32px 16px;
  text-align: center;
  color: var(--c-text-3);
  font-size: 13.5px;
}
.comment-empty span {
  display: block;
  font-size: 26px;
  margin-bottom: 6px;
}

.comment-list {
  display: flex;
  flex-direction: column;
}

.comment-anim-enter-from {
  opacity: 0;
  transform: translateY(-12px);
}
.comment-anim-leave-to {
  opacity: 0;
  transform: translateX(-24px);
}
.comment-anim-enter-active,
.comment-anim-leave-active {
  transition: all var(--dur) var(--ease-out);
}
.comment-anim-move {
  transition: transform var(--dur) var(--ease-out);
}
</style>
