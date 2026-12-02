<template>
  <div class="c-item">
    <div class="c-row">
      <img :src="item.user?.avatar || '/favicon.png'" class="c-avatar" alt="avatar" />

      <div class="c-main">
        <div class="c-meta">
          <strong class="c-author" :class="{ 'is-owner': item.user?.role === 1 }">
            {{ item.user?.nickname || '匿名访客' }}
          </strong>
          <span v-if="item.user?.role === 1" class="c-owner-tag">博主</span>
          <time class="c-time">{{ formatDate(item.created_at) }}</time>
        </div>

        <div class="c-body md-prose" v-html="renderMarkdown(item.content)"></div>

        <div class="c-actions">
          <button type="button" @click="$emit('reply', item)">回复</button>
          <button v-if="isGod" type="button" class="is-danger" @click="$emit('delete', item.id)">
            删除
          </button>
        </div>

        <!-- Nested Replies -->
        <div v-if="item.children?.length" class="c-children">
          <div v-for="child in visibleChildren" :key="child.id" class="c-sub-row">
            <img :src="child.user?.avatar || '/favicon.png'" class="c-avatar c-avatar--sm" alt="avatar" />

            <div class="c-main">
              <div class="c-meta">
                <strong class="c-author" :class="{ 'is-owner': child.user?.role === 1 }">
                  {{ child.user?.nickname || '访客' }}
                </strong>
                <span v-if="child.user?.role === 1" class="c-owner-tag">博主</span>
                <span v-if="child.replyToUser" class="c-reply-to">回复 @{{ child.replyToUser }}</span>
                <time class="c-time">{{ formatDate(child.created_at) }}</time>
              </div>

              <div class="c-body md-prose" v-html="renderMarkdown(child.content)"></div>

              <div class="c-actions">
                <button type="button" @click="$emit('reply', child)">回复</button>
                <button v-if="isGod" type="button" class="is-danger" @click="$emit('delete', child.id)">
                  删除
                </button>
              </div>
            </div>
          </div>

          <div v-if="item.children.length > 3" class="c-expand">
            <button v-if="expandState === 0" type="button" @click="expandState = 1">
              展开其余 {{ item.children.length - 3 }} 条回复 ▾
            </button>
            <button v-else type="button" @click="expandState = 0">
              收起回复 ▴
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { formatDate } from '@/utils/content'
import { renderMarkdown } from '@/utils/markdown'

const props = defineProps({
  item: {
    type: Object,
    required: true,
  },
  isGod: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['reply', 'delete'])

const expandState = ref(0)

const visibleChildren = computed(() => {
  const all = props.item.children || []
  return expandState.value === 0 ? all.slice(0, 3) : all
})
</script>

<style scoped>
.c-item {
  padding: 18px 0;
  border-bottom: 1px dashed var(--c-border);
}
.c-item:last-child {
  border-bottom: none;
}

.c-row,
.c-sub-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.c-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
  border: 1px solid var(--c-border);
  flex-shrink: 0;
}

.c-avatar--sm {
  width: 28px;
  height: 28px;
}

.c-main {
  flex: 1;
  min-width: 0;
}

.c-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 13px;
}

.c-author {
  color: var(--c-text);
  font-weight: 700;
}
.c-author.is-owner {
  color: var(--c-primary);
}

.c-owner-tag {
  padding: 1px 7px;
  border-radius: var(--r-full);
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-size: 10.5px;
  font-weight: 700;
}

.c-reply-to {
  font-size: 12px;
  color: var(--c-sea);
}

.c-time {
  font-size: 11.5px;
  color: var(--c-text-3);
}

.c-body {
  margin-top: 6px;
  font-size: 14.5px;
  line-height: 1.7;
}

.c-body :deep(p) {
  margin: 0.3em 0;
}

.c-actions {
  margin-top: 6px;
  display: flex;
  gap: 12px;
  font-size: 12px;
}

.c-actions button {
  color: var(--c-text-3);
  font-weight: 600;
}
.c-actions button:hover {
  color: var(--c-primary);
}
.c-actions button.is-danger:hover {
  color: var(--c-danger);
}

.c-children {
  margin-top: 14px;
  padding-left: 14px;
  border-left: 2px solid var(--c-border);
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.c-expand button {
  font-size: 12px;
  font-weight: 700;
  color: var(--c-primary);
}
</style>
