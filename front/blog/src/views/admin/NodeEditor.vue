<template>
  <Teleport to="body">
    <div class="editor-overlay" @click.self="$router.back()">
      <div class="editor-modal">
        <!-- Top Bar -->
        <header class="editor-header">
          <input
            v-model="form.title"
            class="title-input"
            placeholder="输入文章或专栏标题..."
          />

          <div class="actions">
            <input
              ref="importInputRef"
              class="hidden-file"
              type="file"
              :accept="importFileAccept"
              @change="handleImportFile"
            />
            <input
              ref="coverInputRef"
              class="hidden-file"
              type="file"
              accept="image/*"
              @change="handleCoverUpload"
            />

            <button
              type="button"
              class="k-btn"
              :class="{ 'is-active-meta': showMetaDrawer }"
              @click="showMetaDrawer = !showMetaDrawer"
            >
              ⚙ 封面与摘要 {{ showMetaDrawer ? '▴' : '▾' }}
            </button>

            <button type="button" class="k-btn" :disabled="importing" @click="openImportPicker">
              {{ importing ? '导入中...' : '导入文档' }}
            </button>

            <select v-model="form.status" class="ed-select">
              <option :value="1">草稿</option>
              <option :value="2">已发布</option>
            </select>

            <select v-model="form.visibility" class="ed-select">
              <option :value="1">公开</option>
              <option :value="2">私密</option>
            </select>

            <button type="button" class="k-btn k-btn--primary" :disabled="saving" @click="handleSave">
              {{ saving ? '保存中...' : '保存发布' }}
            </button>

            <button v-if="form.id > 0" type="button" class="btn-del" @click="handleDelete">
              删除
            </button>
            <button type="button" class="k-btn" title="关闭 (Esc)" @click="$router.back()">
              关闭
            </button>
          </div>
        </header>

        <!-- Collapsible Cover, Summary & Pinned Settings Bar -->
        <div v-if="showMetaDrawer" class="meta-drawer">
          <div class="meta-drawer__col meta-drawer__col--cover">
            <label class="ed-label">文章封面 (Cover URL)</label>
            <div class="cover-controls">
              <input
                v-model="form.cover"
                class="ed-input"
                placeholder="https://... 或点击右侧上传 / 提取首图"
              />
              <button
                type="button"
                class="k-btn"
                :disabled="uploadingCover"
                @click="coverInputRef?.click()"
              >
                {{ uploadingCover ? '上传中...' : '上传图片' }}
              </button>
              <button type="button" class="k-btn" @click="fillFirstImage">
                取正文首图
              </button>
            </div>
            <div v-if="form.cover" class="cover-preview">
              <img :src="form.cover" alt="cover preview" />
              <button type="button" @click="form.cover = ''">移除封面</button>
            </div>
          </div>

          <div class="meta-drawer__col">
            <label class="ed-label">导读摘要 (Summary · 留空自动提取前 140 字)</label>
            <textarea
              v-model="form.summary"
              rows="2"
              class="ed-textarea"
              placeholder="手写一句吸引人的文章导读摘要..."
            ></textarea>

            <div class="meta-switches">
              <label class="switch-item">
                <input v-model="form.is_pinned" type="checkbox" />
                <span>📌 首页置顶推荐</span>
              </label>
              <label class="switch-item">
                <input v-model="form.is_commentable" type="checkbox" />
                <span>💬 开启评论区</span>
              </label>
              <label class="switch-item">
                <span>导入模式：</span>
                <select v-model="importMode" class="ed-select">
                  <option value="replace">覆盖正文</option>
                  <option value="append">追加正文</option>
                </select>
              </label>
            </div>
          </div>
        </div>

        <!-- ByteMD Body -->
        <div class="editor-main">
          <Editor
            :value="form.content"
            :plugins="plugins"
            :locale="zhHans"
            placeholder="开始你的创作..."
            @change="handleChange"
            @upload="handleUploadImages"
          />
        </div>

        <!-- Footer Attributes -->
        <footer class="editor-footer">
          <div class="footer-group meta-counts">
            <span>字数: {{ wordCount }}</span>
            <span>行数: {{ lineCount }}</span>
          </div>

          <div class="footer-group">
            <label>URL 别名:</label>
            <input v-model="form.slug" class="ed-input slug-input" placeholder="留空自动生成" />
          </div>

          <div class="footer-group">
            <label>所属分类:</label>
            <select v-model.number="form.parent_id" class="ed-select">
              <option :value="0">/ (根目录)</option>
              <option
                v-for="folder in flattenedFolders"
                :key="folder.id"
                :value="folder.id"
              >
                {{ folder.label }}
              </option>
            </select>
          </div>

          <div class="footer-group">
            <label>节点类型:</label>
            <select v-model.number="form.type" class="ed-select">
              <option :value="1">普通文章</option>
              <option :value="2">分类专栏</option>
            </select>
          </div>

          <div class="footer-group">
            <label>排序权重:</label>
            <input v-model.number="form.sort" type="number" class="ed-input sort-input" placeholder="0" />
          </div>
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { computed, getCurrentInstance, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Editor } from '@bytemd/vue-next'
import gfm from '@bytemd/plugin-gfm'
import highlight from '@bytemd/plugin-highlight'
import zhHans from 'bytemd/locales/zh_Hans.json'
import 'bytemd/dist/index.css'

import { deleteNode, upsertNode, uploadImage } from '@/api/admin'
import { getNavTree, getNodeDetail } from '@/api/node'
import { usePosts } from '@/composables/usePosts'
import { extractFirstImageUrl } from '@/utils/content'
import { importBlogFile, importFileAccept } from '@/utils/fileImport'

const plugins = [gfm(), highlight()]
const route = useRoute()
const router = useRouter()
const { proxy } = getCurrentInstance()
const { loadNavTree } = usePosts()

const saving = ref(false)
const importing = ref(false)
const uploadingCover = ref(false)
const showMetaDrawer = ref(false)
const importInputRef = ref(null)
const coverInputRef = ref(null)
const importMode = ref('replace')
const folders = ref([])

const form = ref({
  id: 0,
  title: '',
  summary: '',
  content: '',
  cover: '',
  slug: '',
  parent_id: 0,
  sort: 0,
  type: 1,
  status: 2,
  visibility: 1,
  is_commentable: true,
  is_pinned: false,
})

const wordCount = computed(() => form.value.content.length)
const lineCount = computed(() => form.value.content.split('\n').length)

const flatten = (nodes, depth = 0) => {
  let result = []
  nodes.forEach((node) => {
    if (node.type === 2 && node.id !== form.value.id) {
      const prefix = depth > 0 ? `${'  '.repeat(depth - 1)}└ ` : ''
      result.push({
        id: node.id,
        label: prefix + node.title,
      })
      if (node.children?.length) {
        result = result.concat(flatten(node.children, depth + 1))
      }
    }
  })
  return result
}

const flattenedFolders = computed(() => flatten(folders.value))

const handleKeydown = (event) => {
  if (event.key === 'Escape') {
    router.back()
  }
}

const handleChange = (value) => {
  form.value.content = value
}

const openImportPicker = () => {
  importInputRef.value?.click()
}

function resolveUploadedUrl(rawUrl = '') {
  if (/^https?:\/\//i.test(rawUrl)) return rawUrl
  const apiBase = (import.meta.env.VITE_API_BASE_URL || '/api').replace('/api', '')
  return `${apiBase}${rawUrl}`
}

async function handleCoverUpload(event) {
  const file = event.target.files?.[0]
  if (!file) return
  uploadingCover.value = true
  try {
    const fd = new FormData()
    fd.append('file', file)
    const res = await uploadImage(fd)
    form.value.cover = resolveUploadedUrl(res.url)
    proxy?.$toast?.add('封面上传成功', 'success')
  } catch {
    proxy?.$toast?.add('封面上传失败', 'error')
  } finally {
    uploadingCover.value = false
    event.target.value = ''
  }
}

function fillFirstImage() {
  const url = extractFirstImageUrl(form.value.content)
  if (url) {
    form.value.cover = url
    proxy?.$toast?.add('已提取正文第一张图片作为封面', 'success')
  } else {
    proxy?.$toast?.add('正文中未找到 Markdown 图片链接', 'warning')
  }
}

const appendImportedContent = (currentContent, importedContent) => {
  if (!currentContent.trim()) return importedContent
  return `${currentContent.replace(/\s+$/, '')}\n\n${importedContent}`
}

const applyImportedMeta = (importedArticle) => {
  if (!form.value.title.trim() && importedArticle.title) {
    form.value.title = importedArticle.title
  }
  if (!form.value.slug.trim() && importedArticle.slug) {
    form.value.slug = importedArticle.slug
  }
  if (!form.value.cover && importedArticle.cover) {
    form.value.cover = importedArticle.cover
  }
  if (importedArticle.status?.toLowerCase() === 'draft') {
    form.value.status = 1
  }
  if (importedArticle.visibility?.toLowerCase() === 'private') {
    form.value.visibility = 2
  }
}

const handleImportFile = async (event) => {
  const file = event.target.files?.[0]
  if (!file) return

  importing.value = true
  try {
    const importedArticle = await importBlogFile(file)
    if (!importedArticle.content) {
      proxy?.$toast?.add('文件没有可导入的正文内容', 'warning')
      return
    }
    form.value.content =
      importMode.value === 'append'
        ? appendImportedContent(form.value.content, importedArticle.content)
        : importedArticle.content
    applyImportedMeta(importedArticle)

    const warningText = importedArticle.warnings.length
      ? `，另有 ${importedArticle.warnings.length} 条转换提示`
      : ''
    proxy?.$toast?.add(`已导入 ${file.name}${warningText}`, 'success')
  } catch (error) {
    console.error(error)
    proxy?.$toast?.add(error.message || '导入文件失败', 'error')
  } finally {
    importing.value = false
    event.target.value = ''
  }
}

const handleUploadImages = async (files) => {
  return Promise.all(
    files.map(async (file) => {
      const formData = new FormData()
      formData.append('file', file)
      const res = await uploadImage(formData)
      return {
        url: resolveUploadedUrl(res.url),
        title: file.name,
        alt: file.name,
      }
    }),
  )
}

const handleSave = async () => {
  if (!form.value.title.trim()) {
    proxy?.$toast?.add('标题不能为空', 'error')
    return
  }

  saving.value = true
  try {
    const res = await upsertNode({ ...form.value })
    await loadNavTree(true)
    proxy?.$toast?.add('保存成功 🐚', 'success')
    router.push(res.slug === 'home' ? '/' : `/n/${res.slug}`)
  } catch (error) {
    console.error(error)
    proxy?.$toast?.add('保存失败', 'error')
  } finally {
    saving.value = false
  }
}

const handleDelete = async () => {
  if (!window.confirm('确定要删除该节点及其子内容吗？操作不可恢复。')) return
  try {
    await deleteNode(form.value.id)
    await loadNavTree(true)
    proxy?.$toast?.add('已删除', 'success')
    router.push('/')
  } catch {
    proxy?.$toast?.add('删除失败', 'error')
  }
}

onMounted(async () => {
  try {
    folders.value = await getNavTree()
  } catch (error) {
    console.error('Failed to load folders', error)
  }

  const slug = route.params.slug
  if (slug && slug !== 'new') {
    try {
      const data = await getNodeDetail(slug)
      form.value = {
        ...form.value,
        ...data,
      }
      if (data.cover || data.is_pinned) {
        showMetaDrawer.value = true
      }
    } catch {
      proxy?.$toast?.add('加载文章失败', 'error')
    }
  }

  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<style scoped>
.editor-overlay {
  position: fixed;
  inset: 0;
  z-index: 900;
  display: flex;
  justify-content: center;
  align-items: center;
  background: rgba(12, 18, 28, 0.56);
  backdrop-filter: blur(8px);
}

.editor-modal {
  width: 94%;
  max-width: 1260px;
  height: 92vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: var(--r-lg);
  border: 1px solid var(--c-border);
  background: var(--c-card);
  box-shadow: var(--shadow-float);
  animation: slide-in 0.25s var(--ease-out);
}

.editor-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 20px;
  border-bottom: 1px solid var(--c-border);
  background: var(--c-bg-soft);
  flex-shrink: 0;
}

.title-input {
  flex: 1;
  min-width: 180px;
  border: none;
  outline: none;
  background: transparent;
  color: var(--c-text);
  font-size: 21px;
  font-weight: 800;
}

.actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.hidden-file {
  display: none;
}

.is-active-meta {
  border-color: var(--c-primary);
  color: var(--c-primary);
  background: var(--c-primary-soft);
}

.ed-select,
.ed-input,
.ed-textarea {
  border: 1px solid var(--c-border);
  background: var(--c-card);
  color: var(--c-text);
  border-radius: var(--r-sm);
  outline: none;
  font-size: 13px;
}

.ed-select {
  height: 34px;
  padding: 0 10px;
  border-radius: var(--r-full);
}

.ed-input {
  height: 34px;
  padding: 0 12px;
}

.ed-textarea {
  width: 100%;
  padding: 8px 12px;
  resize: vertical;
}

.btn-del {
  height: 34px;
  padding: 0 14px;
  border-radius: var(--r-full);
  background: var(--c-danger-soft);
  color: var(--c-danger);
  font-size: 13px;
  font-weight: 700;
}

/* Metadata & Cover Drawer */
.meta-drawer {
  display: grid;
  grid-template-columns: 1.1fr 1fr;
  gap: 20px;
  padding: 14px 20px;
  background: var(--c-bg);
  border-bottom: 1px solid var(--c-border);
  flex-shrink: 0;
}

.meta-drawer__col {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.ed-label {
  font-size: 12px;
  font-weight: 700;
  color: var(--c-text-2);
}

.cover-controls {
  display: flex;
  gap: 8px;
}

.cover-controls .ed-input {
  flex: 1;
}

.cover-preview {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.cover-preview img {
  height: 54px;
  width: 96px;
  object-fit: cover;
  border-radius: 6px;
  border: 1px solid var(--c-border);
}

.cover-preview button {
  font-size: 12px;
  color: var(--c-danger);
}

.meta-switches {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
  margin-top: 2px;
  font-size: 12.5px;
  color: var(--c-text-2);
}

.switch-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  font-weight: 600;
}

.switch-item input {
  accent-color: var(--c-primary);
}

/* Editor Main */
.editor-main {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.editor-footer {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 18px;
  padding: 10px 20px;
  border-top: 1px solid var(--c-border);
  background: var(--c-bg-soft);
  flex-shrink: 0;
  font-size: 12.5px;
}

.meta-counts {
  display: flex;
  gap: 12px;
  font-family: var(--font-mono);
  color: var(--c-text-3);
}

.footer-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.footer-group label {
  font-weight: 700;
  color: var(--c-text-2);
}

.slug-input {
  width: 160px;
}

.sort-input {
  width: 64px;
}

:deep(.bytemd) {
  height: 100% !important;
  border: none;
  background: var(--c-card);
  color: var(--c-text);
}

:deep(.bytemd-toolbar) {
  background: var(--c-bg);
  border-bottom: 1px solid var(--c-border);
  color: var(--c-text-2);
}

:deep(.bytemd-status) {
  display: none !important;
}

:deep(.bytemd-body) {
  height: calc(100% - 41px);
}

:deep(.bytemd-editor),
:deep(.bytemd-preview),
:deep(.bytemd-editor .CodeMirror) {
  background: var(--c-card);
  color: var(--c-text);
}

@media (max-width: 900px) {
  .meta-drawer {
    grid-template-columns: 1fr;
  }
  .editor-header {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
