<template>
  <div class="flinks-wrap">
    <div class="section-label">
      <span class="section-label__title">DIRECTORY · 友情链接</span>
      <div class="flinks-actions">
        <button v-if="links.length > 1" type="button" class="action-text" @click="randomVisit">
          随机拜访
        </button>
        <button v-if="userStore.isGod" type="button" class="action-text action-text--accent" @click="openAdd">
          新增友链
        </button>
      </div>
    </div>

    <div v-if="links.length" class="flinks-grid">
      <a
        v-for="link in links"
        :key="link.id"
        :href="link.url"
        target="_blank"
        rel="noopener noreferrer"
        class="flink-card"
      >
        <div class="flink-avatar">
          <img
            v-if="link.avatar && !brokenAvatars[link.id]"
            :src="link.avatar"
            :alt="link.name"
            @error="brokenAvatars[link.id] = true"
          />
          <span v-else>{{ link.name?.slice(0, 1) || '·' }}</span>
        </div>

        <div class="flink-info">
          <div class="flink-name-row">
            <strong class="flink-name">{{ link.name }}</strong>
            <span class="flink-arrow">↗</span>
          </div>
          <p class="flink-desc">{{ link.desc || '暂无简介' }}</p>
        </div>

        <div v-if="userStore.isGod" class="flink-admin" @click.prevent.stop>
          <button type="button" title="编辑" @click="openEdit(link)">编辑</button>
          <button type="button" title="删除" @click="handleDel(link.id)">删除</button>
        </div>
      </a>
    </div>

    <p v-else class="flinks-empty">暂未添加友链，欢迎在下方评论区留言交换。</p>

    <BaseModal v-model:visible="showModal" :title="form.id ? '编辑友链' : '新增友链'">
      <div class="f-field">
        <label>站点名称 *</label>
        <input v-model="form.name" class="f-input" placeholder="站点名称" />
      </div>
      <div class="f-field">
        <label>站点地址 URL *</label>
        <input v-model="form.url" class="f-input" placeholder="https://..." />
      </div>
      <div class="f-field">
        <label>头像地址 Avatar URL</label>
        <input v-model="form.avatar" class="f-input" placeholder="https://.../avatar.png（可选）" />
      </div>
      <div class="f-field">
        <label>一句话简介</label>
        <input v-model="form.desc" class="f-input" placeholder="记录技术与生活" />
      </div>
      <div class="f-field">
        <label>排序权重（越小越靠前）</label>
        <input v-model.number="form.sort" type="number" class="f-input" placeholder="0" />
      </div>

      <template #footer>
        <button type="button" class="btn btn--sm" @click="showModal = false">取消</button>
        <button type="button" class="btn btn--primary btn--sm" @click="handleSave">保存</button>
      </template>
    </BaseModal>
  </div>
</template>

<script setup>
import { getCurrentInstance, onMounted, reactive, ref } from 'vue'
import { createLink, deleteLink, getLinks } from '@/api/link'
import { useUserStore } from '@/store/user'
import BaseModal from '@/components/ui/BaseModal.vue'

const { proxy } = getCurrentInstance()
const userStore = useUserStore()

const links = ref([])
const brokenAvatars = reactive({})
const showModal = ref(false)

const form = ref({
  id: 0,
  name: '',
  url: '',
  avatar: '',
  desc: '',
  sort: 0,
})

async function load() {
  try {
    links.value = (await getLinks()) || []
  } catch (err) {
    console.error(err)
  }
}

function openAdd() {
  form.value = { id: 0, name: '', url: '', avatar: '', desc: '', sort: 0 }
  showModal.value = true
}

function openEdit(link) {
  form.value = { ...link }
  showModal.value = true
}

async function handleSave() {
  if (!form.value.name.trim() || !form.value.url.trim()) {
    proxy?.$toast?.add('请填写站点名称和链接地址', 'warning')
    return
  }
  try {
    await createLink({ ...form.value })
    proxy?.$toast?.add(form.value.id ? '友链已更新' : '友链已添加', 'success')
    showModal.value = false
    await load()
  } catch {
    proxy?.$toast?.add('保存失败', 'error')
  }
}

async function handleDel(id) {
  if (!window.confirm('确认删除这个友链吗？')) return
  try {
    await deleteLink(id)
    proxy?.$toast?.add('友链已删除', 'success')
    await load()
  } catch {
    proxy?.$toast?.add('删除失败', 'error')
  }
}

function randomVisit() {
  if (!links.value.length) return
  const chosen = links.value[Math.floor(Math.random() * links.value.length)]
  if (chosen?.url) {
    window.open(chosen.url, '_blank', 'noopener,noreferrer')
  }
}

onMounted(load)
</script>

<style scoped>
.flinks-wrap {
  margin-top: 36px;
}

.flinks-actions {
  display: flex;
  gap: 14px;
}

.action-text {
  font-size: 12px;
  color: var(--c-text-3);
  transition: color var(--dur-fast);
}

.action-text:hover {
  color: var(--c-text);
}

.action-text--accent {
  color: var(--c-accent);
}

.flinks-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  margin-top: 20px;
}

.flink-card {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 16px 18px;
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--c-surface);
  transition: border-color var(--dur-fast), background-color var(--dur-fast);
}

.flink-card:hover {
  border-color: var(--c-accent-border);
  background: var(--c-bg-soft);
}

.flink-avatar {
  width: 42px;
  height: 42px;
  border-radius: 50%;
  flex-shrink: 0;
  overflow: hidden;
  display: grid;
  place-items: center;
  background: var(--c-bg-soft);
  border: 1px solid var(--c-border);
  font-family: var(--font-serif);
  font-size: 17px;
  color: var(--c-text-2);
}

.flink-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.flink-info {
  flex: 1;
  min-width: 0;
}

.flink-name-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.flink-name {
  font-size: 15px;
  font-weight: 500;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color var(--dur-fast);
}

.flink-card:hover .flink-name {
  color: var(--c-accent);
}

.flink-arrow {
  font-size: 12px;
  color: var(--c-text-3);
  flex-shrink: 0;
}

.flink-desc {
  margin-top: 4px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--c-text-2);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.flink-admin {
  position: absolute;
  right: 12px;
  bottom: 10px;
  display: flex;
  gap: 8px;
  font-size: 11px;
  background: var(--c-surface);
  padding: 2px 6px;
  border-radius: var(--r-xs);
  border: 1px solid var(--c-border-soft);
}

.flink-admin button {
  color: var(--c-text-3);
}

.flink-admin button:hover {
  color: var(--c-accent);
}

.flinks-empty {
  padding: 32px 0;
  color: var(--c-text-3);
  font-size: 13.5px;
}

.f-field {
  margin-bottom: 14px;
}

.f-field label {
  display: block;
  margin-bottom: 6px;
  font-size: 12.5px;
  color: var(--c-text-2);
}

.f-input {
  width: 100%;
  height: 36px;
  padding: 0 12px;
  border-radius: var(--r-sm);
  border: 1px solid var(--c-border);
  background: var(--c-bg);
  color: var(--c-text);
  outline: none;
}

.f-input:focus {
  border-color: var(--c-accent);
}

@media (max-width: 640px) {
  .flinks-grid {
    grid-template-columns: 1fr;
  }
}
</style>
