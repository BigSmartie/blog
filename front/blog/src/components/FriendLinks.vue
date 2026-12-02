<template>
  <div class="flinks-wrap">
    <div class="flinks-hd">
      <div>
        <h3>🌊 友链海岸线</h3>
        <p>海内存知己，天涯若比邻</p>
      </div>

      <div class="flinks-hd__actions">
        <button
          v-if="links.length > 1"
          type="button"
          class="k-btn"
          :disabled="spinning"
          @click="randomVisit"
        >
          🎲 随机拜访
        </button>
        <button v-if="userStore.isGod" type="button" class="k-btn k-btn--primary" @click="openAdd">
          ＋ 新增友链
        </button>
      </div>
    </div>

    <div v-if="links.length" class="flinks-grid">
      <a
        v-for="(link, idx) in links"
        :key="link.id"
        v-reveal:zoom="idx * 50"
        :href="link.url"
        target="_blank"
        rel="noopener noreferrer"
        class="flink-card"
        :class="{ 'is-roulette': highlightIndex === idx }"
      >
        <div class="flink-avatar" :style="avatarBg(link)">
          <img
            v-if="link.avatar && !brokenAvatars[link.id]"
            :src="link.avatar"
            :alt="link.name"
            @error="brokenAvatars[link.id] = true"
          />
          <span v-else>{{ link.name?.slice(0, 1) || '✦' }}</span>
        </div>

        <div class="flink-info">
          <strong class="flink-name">{{ link.name }}</strong>
          <p class="flink-desc">{{ link.desc || '这位朋友还没有留下站点签名～' }}</p>
        </div>

        <div v-if="userStore.isGod" class="flink-admin" @click.prevent.stop>
          <button type="button" title="编辑" @click="openEdit(link)">✎</button>
          <button type="button" title="删除" @click="handleDel(link.id)">×</button>
        </div>
      </a>
    </div>

    <p v-else class="flinks-empty">还没有添加友链，欢迎在下方评论区交换友链 🐚</p>

    <BaseModal v-model:visible="showModal" :title="form.id ? '编辑友链' : '新增友链'">
      <div class="f-field">
        <label>站点名称 *</label>
        <input v-model="form.name" class="f-input" placeholder="例如：余弦の博客" />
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
        <button type="button" class="k-btn" @click="showModal = false">取消</button>
        <button type="button" class="k-btn k-btn--primary" @click="handleSave">保存</button>
      </template>
    </BaseModal>
  </div>
</template>

<script setup>
import { getCurrentInstance, onMounted, reactive, ref } from 'vue'
import { createLink, deleteLink, getLinks } from '@/api/link'
import { useUserStore } from '@/store/user'
import BaseModal from '@/components/ui/BaseModal.vue'
import { hashToIndex } from '@/utils/content'

const { proxy } = getCurrentInstance()
const userStore = useUserStore()

const links = ref([])
const brokenAvatars = reactive({})
const showModal = ref(false)
const spinning = ref(false)
const highlightIndex = ref(-1)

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

function avatarBg(link) {
  const idx = hashToIndex(link.name || '', 4)
  return { background: `var(--grad-tide-${idx})` }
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
    proxy?.$toast?.add(form.value.id ? '友链已更新' : '友链添加成功', 'success')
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
  if (!links.value.length || spinning.value) return
  spinning.value = true
  const target = Math.floor(Math.random() * links.value.length)
  const totalSteps = links.value.length * 2 + target
  let step = 0

  const tick = () => {
    highlightIndex.value = step % links.value.length
    if (step >= totalSteps) {
      spinning.value = false
      const chosen = links.value[target]
      window.setTimeout(() => {
        window.open(chosen.url, '_blank', 'noopener,noreferrer')
        highlightIndex.value = -1
      }, 360)
      return
    }
    step++
    window.setTimeout(tick, 70 + step * 10)
  }
  tick()
}

onMounted(load)
</script>

<style scoped>
.flinks-wrap {
  margin-top: 28px;
  padding-top: 24px;
  border-top: 1px dashed var(--c-border);
}

.flinks-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 18px;
}

.flinks-hd h3 {
  font-size: 20px;
  font-weight: 800;
}

.flinks-hd p {
  font-size: 12.5px;
  color: var(--c-text-3);
}

.flinks-hd__actions {
  display: flex;
  gap: 8px;
}

.flinks-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 14px;
}

/* Signature Hover Animation: Avatar Shrinks + Info Slides Over */
.flink-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 15px 16px;
  border-radius: var(--r-md);
  background: var(--c-bg-elevated);
  border: 1px solid var(--c-border);
  overflow: hidden;
  transition: background var(--dur) var(--ease-out),
              border-color var(--dur),
              box-shadow var(--dur);
}

.flink-avatar {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  flex-shrink: 0;
  overflow: hidden;
  display: grid;
  place-items: center;
  color: #fff;
  font-weight: 800;
  font-size: 20px;
  transition: transform 0.45s var(--ease-out), opacity 0.35s;
}

.flink-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.flink-info {
  flex: 1;
  min-width: 0;
  transition: transform 0.45s var(--ease-out);
}

.flink-name {
  display: block;
  font-size: 15.5px;
  font-weight: 700;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color var(--dur-fast);
}

.flink-desc {
  margin-top: 3px;
  font-size: 12.5px;
  color: var(--c-text-2);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  transition: color var(--dur-fast);
}

.flink-card:hover,
.flink-card.is-roulette {
  background: var(--c-primary-grad);
  border-color: transparent;
  box-shadow: var(--shadow-hover);
}

.flink-card:hover .flink-avatar {
  transform: scale(0);
  opacity: 0;
}

.flink-card:hover .flink-info {
  transform: translateX(-70px);
}

.flink-card:hover .flink-name,
.flink-card:hover .flink-desc,
.flink-card.is-roulette .flink-name,
.flink-card.is-roulette .flink-desc {
  color: #fff;
}

.flink-admin {
  position: absolute;
  top: 6px;
  right: 8px;
  display: flex;
  gap: 4px;
  z-index: 2;
}

.flink-admin button {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.28);
  color: #fff;
  font-size: 12px;
  display: grid;
  place-items: center;
}
.flink-admin button:hover {
  background: var(--c-danger);
}

.flinks-empty {
  padding: 28px 0;
  text-align: center;
  color: var(--c-text-3);
  font-size: 13.5px;
}

.f-field {
  margin-bottom: 12px;
}
.f-field label {
  display: block;
  margin-bottom: 5px;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-text-2);
}
.f-input {
  width: 100%;
  height: 38px;
  padding: 0 12px;
  border-radius: var(--r-sm);
  border: 1px solid var(--c-border);
  background: var(--c-bg);
  color: var(--c-text);
  outline: none;
}
.f-input:focus {
  border-color: var(--c-primary);
}
</style>
