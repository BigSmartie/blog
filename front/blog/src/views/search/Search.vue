<template>
  <div class="search-page vellum-sheet">
    <header class="page-head">
      <p class="page-eyebrow">SEARCH · ARCHIVE</p>
      <h1 class="page-title">站内<em>检索</em></h1>
      <p class="page-subtitle">
        {{ keyword ? `关键词「${keyword}」共找到 ${list.length} 条结果` : '输入标题或正文关键词进行全文检索' }}
      </p>
    </header>

    <form class="search-form" @submit.prevent="submitQuery">
      <input
        v-model="inputVal"
        class="search-input"
        placeholder="输入关键词回车搜索..."
      />
      <button type="submit" class="btn btn--primary">检索</button>
    </form>

    <div v-if="loading" class="search-state">正在检索...</div>
    <div v-else-if="!keyword" class="search-state">输入关键词开始搜索。</div>
    <div v-else-if="!list.length" class="search-state">没有找到与「{{ keyword }}」相关的文章。</div>

    <div v-else class="search-results">
      <PostCard v-for="item in list" :key="item.id" :post="item" />
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { searchNodes } from '@/api/node'
import PostCard from '@/components/home/PostCard.vue'

const route = useRoute()
const router = useRouter()

const keyword = ref('')
const inputVal = ref('')
const list = ref([])
const loading = ref(false)

async function doSearch() {
  const q = String(route.query.q || '').trim()
  keyword.value = q
  inputVal.value = q
  document.title = q ? `搜索：${q} · BigSmartie` : '站内检索 · BigSmartie'
  if (!q) {
    list.value = []
    return
  }
  loading.value = true
  try {
    list.value = (await searchNodes(q)) || []
  } finally {
    loading.value = false
  }
}

function submitQuery() {
  router.push({ path: '/search', query: inputVal.value.trim() ? { q: inputVal.value.trim() } : {} })
}

watch(() => route.query.q, doSearch)
onMounted(doSearch)
</script>

<style scoped>
.search-page {
  max-width: 780px;
  margin: 0 auto;
}

.search-form {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
}

.search-input {
  flex: 1;
  height: 40px;
  padding: 0 14px;
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--c-surface);
  font-size: 14.5px;
  outline: none;
  transition: border-color var(--dur-fast);
}

.search-input:focus {
  border-color: var(--c-accent);
}

.search-state {
  padding: 56px 0;
  text-align: center;
  font-size: 14px;
  color: var(--c-text-3);
}
</style>
