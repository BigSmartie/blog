<template>
  <div class="search-view">
    <Teleport v-if="heroSlotEl" :to="heroSlotEl">
      <PageBanner
        kicker="SEARCH"
        title="站内检索"
        :subtitle="keyword ? `关键词「${keyword}」共找到 ${list.length} 条结果` : '输入关键词查找文章'"
        tone="sea"
      />
    </Teleport>

    <div class="main-panel">
      <form class="search-bar" @submit.prevent="submitQuery">
        <input v-model="inputVal" placeholder="输入关键词回车搜索..." />
        <button type="submit" class="k-btn k-btn--primary">搜索</button>
      </form>

      <div v-if="loading" class="search-state">🌊 正在搜索文章...</div>
      <div v-else-if="!keyword" class="search-state">🐚 请输入关键词开始搜索</div>
      <div v-else-if="!list.length" class="search-state">🍾 没有找到匹配的内容，换个词试试？</div>

      <div v-else class="search-results">
        <PostCard
          v-for="(item, idx) in list"
          :key="item.id"
          :post="item"
          :reverse="idx % 2 === 1"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { inject, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { searchNodes } from '@/api/node'
import PageBanner from '@/components/layout/PageBanner.vue'
import PostCard from '@/components/home/PostCard.vue'

const heroSlotEl = inject('heroSlotEl', ref(null))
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
.search-bar {
  display: flex;
  gap: 10px;
  margin-bottom: 22px;
}

.search-bar input {
  flex: 1;
  height: 40px;
  padding: 0 16px;
  border-radius: var(--r-full);
  border: 1px solid var(--c-border);
  background: var(--c-bg);
  outline: none;
}
.search-bar input:focus {
  border-color: var(--c-primary);
}

.search-state {
  padding: 48px 20px;
  text-align: center;
  color: var(--c-text-3);
}

.search-results {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
</style>
