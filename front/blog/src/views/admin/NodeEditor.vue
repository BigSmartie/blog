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
              class="btn btn--sm"
              :class="{ 'is-active-meta': showMetaDrawer }"
              @click="showMetaDrawer = !showMetaDrawer"
            >
              封面与摘要
            </button>

            <button type="button" class="btn btn--sm" :disabled="importing" @click="openImportPicker">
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

            <button type="button" class="btn btn--primary btn--sm" :disabled="saving" @click="handleSave">
              {{ saving ? '保存中...' : '保存发布' }}
            </button>

            <button v-if="form.id > 0" type="button" class="btn btn--danger btn--sm" @click="handleDelete">
              删除
            </button>

            <button type="button" class="btn btn--ghost btn--sm" title="关闭 (Esc)" @click="$router.back()">
              关闭
            </button>
          </div>
        </header>

        <!-- Collapsible Cover & Summary Drawer -->
        <div v-if="showMetaDrawer" class="meta-drawer">
          <div class="meta-drawer__col">
            <label class="ed-label">文章封面 URL</label>
            <div class="cover-controls">
              <input
                v-model="form.cover"
                class="ed-input"
                placeholder="https://... 或上传 / 提取首图"
              />
              <button
                type="button"
                class="btn btn--sm"
                :disabled="uploadingCover"
                @click="coverInputRef?.click()"
              >
                {{ uploadingCover ? '上传中...' : '上传' }}
              </button>
              <button type="button" class="btn btn--sm" @click="fillFirstImage">取首图</button>
            </div>
            <div v-if="form.cover" class="cover-preview">
              <img :src="form.cover" alt="cover preview" />
              <button type="button" @click="form.cover = ''">移除封面</button>
            </div>
          </div>

          <div class="meta-drawer__col">
            <label class="ed-label">导读摘要（留空则自动提取）</label>
            <textarea
              v-model="form.summary"
              rows="2"
              class="ed-textarea"
              placeholder="简要概括文章核心内容..."
            ></textarea>

            <div class="meta-switches">
              <label class="switch-item">
                <input v-model="form.is_pinned" type="checkbox" />
                <span>首页置顶</span>
              </label>
              <label class="switch-item">
                <input v-model="form.is_commentable" type="checkbox" />
                <span>允许评论</span>
              </label>
              <label class="switch-item">
                <span>导入模式</span>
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
            placeholder="开始写作..."
            @change="handleChange"
            @upload="handleUploadImages"
          />
        </div>

        <!-- Footer Attributes -->
        <footer class="editor-footer">
          <div class="footer-group meta-counts mono-num">
            <span>{{ wordCount }} 字</span>
            <span>{{ lineCount }} 行</span>
          </div>

          <div class="footer-group">
            <label>Slug</label>
            <input v-model="form.slug" class="ed-input slug-input mono-num" placeholder="留空自动生成" />
          </div>

          <div class="footer-group">
            <label>所属专栏</label>
            <select v-model.number="form.parent_id" class="ed-select">
              <option :value="0">/ (根目录)</option>
              <option v-for="folder in flattenedFolders" :key="folder.id" :value="folder.id">
                {{ folder.label }}
              </option>
            </select>
          </div>

          <div class="footer-group">
            <label>类型</label>
            <select v-model.number="form.type" class="ed-select">
              <option :value="1">普通文章</option>
              <option :value="2">分类专栏</option>
            </select>
          </div>

          <div class="footer-group">
            <label>排序</label>
            <input v-model.number="form.sort" type="number" class="ed-input sort-input mono-num" placeholder="0" />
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
      result.push({ id: node.id, label: prefix + node.title })
      if (node.children?.length) {
        result = result.concat(flatten(node.children, depth + 1))
      }
    }
  })
  return result
}

const flattenedFolders = computed(() => flatten(folders.value))

const handleKeydown = (event) => {
  if (event.key === 'Escape') router.back()
}

const handleChange = (value) => {
  form.value.content = value
}

const openImportPicker = () => importInputRef.value?.click()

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
    proxy?.$toast?.add('已提取正文首图作为封面', 'success')
  } else {
    proxy?.$toast?.add('正文中未找到 Markdown 图片链接', 'warning')
  }
}

const appendImportedContent = (currentContent, importedContent) => {
  if (!currentContent.trim()) return importedContent
  return `${currentContent.replace(/\s+$/, '')}\n\n${importedContent}`
}

const applyImportedMeta = (importedArticle) => {
  if (!form.value.title.trim() && importedArticle.title) form.value.title = importedArticle.title
  if (!form.value.slug.trim() && importedArticle.slug) form.value.slug = importedArticle.slug
  if (!form.value.cover && importedArticle.cover) form.value.cover = importedArticle.cover
  if (importedArticle.status?.toLowerCase() === 'draft') form.value.status = 1
  if (importedArticle.visibility?.toLowerCase() === 'private') form.value.visibility = 2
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
    proxy?.$toast?.add('保存成功', 'success')
    router.push(res.slug === 'home' || res.slug === 'shelf' ? '/' : `/n/${res.slug}`)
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
      form.value = { ...form.value, ...data }
      if (data.cover || data.is_pinned) showMetaDrawer.value = true
    } catch {
      proxy?.$toast?.add('加载文章失败', 'error')
    }
  } else if (route.query.preset === 'shelf') {
    form.value.title = '书影音与摘录'
    form.value.slug = 'shelf'
    form.value.is_commentable = false
    form.value.content = [
      '## 书',
      '- 数据密集型应用系统设计 | Martin Kleppmann | 重读 | 每隔一段时间翻开，对分布式一致性与存储引擎都会有新理解。',
      '- 瓦尔登湖 | 亨利·戴维·梭罗 | 在读 | 在快节奏的工程迭代里，留一点安静观察生活的余地。',
      '',
      '## 影',
      '- 完美的日子 | 维姆·文德斯 · 2023 | 已看 | 把日常琐碎拍出光线与秩序感，静水深流。',
      '- 葬送的芙莉莲 | 斋藤圭一郎 | 常驻 | 关于时间、告别与慢慢理解他人的温柔公路片。',
      '',
      '## 摘录',
      '> 所谓长期主义，并不是宏大的宣言，而是在没有人催促的时候，依然愿意把一件小事打磨干净。 —— 读书随记',
      '> Simplicity is prerequisite for reliability. —— Edsger W. Dijkstra',
      '> 慢下来并非停滞，而是让注意力回到真正值得被记住的细节上。 —— 案头摘录',
    ].join('\n')
  } else if (route.query.preset === 'about') {
    form.value.title = '关于 BigSmartie'
    form.value.summary = '个人技术记录、阅读摘录与站点的长期建设笔记。'
    form.value.slug = 'about'
    form.value.is_commentable = true
    showMetaDrawer.value = true
    form.value.content = [
      '## 简介',
      '你好，我是 **BigSmartie**。一名关注后端工程架构与前端细节质感的全栈开发者。',
      '',
      '我倾向于把复杂系统拆解成克制而清晰的结构——正如这个博客底层的「万物皆节点」树状模型。这里记录我的工程实践、系统阅读笔记与一些长期思考。',
      '',
      '## 关注领域',
      '- 后端架构 | Go、Gin、GORM、高并发服务设计与接口契约建模',
      '- 前端界面 | Vue 3、Vite、排版系统与克制的阅读交互体验',
      '- 数据与存储 | MySQL 索引优化、树状内容模型与缓存策略',
      '- 工程与部署 | Linux 服务运维、自动化 CI/CD 流水线与可观测性',
      '',
      '## 站点演变',
      '- 2026-01 | 确立「万物皆节点」单表内核 | 以单一树状 nodes 表统一管理文章、专栏与独立页面，实现前台即后台的轻量写作流。',
      '- 2026-04 | 完善写作与阅读工作流 | 接入 Gitee OAuth、文档导入、图片上传、代码高亮与 KaTeX 数学公式渲染。',
      '- 2026-12 | 重构为静奢流光与书房排版体系 | 引入十色按日轮换 WebGL 流动光幕、霞鹜文楷排版与个人门厅架构。',
    ].join('\n')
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
  background: rgba(18, 16, 14, 0.56);
}

.editor-modal {
  width: 95%;
  max-width: 1280px;
  height: 92vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: var(--r-md);
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  box-shadow: var(--shadow-popover);
}

.editor-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 20px;
  border-bottom: 1px solid var(--c-border);
  background: var(--c-bg);
  flex-shrink: 0;
}

.title-input {
  flex: 1;
  min-width: 180px;
  border: none;
  outline: none;
  background: transparent;
  color: var(--c-text);
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 500;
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
  border-color: var(--c-accent);
  color: var(--c-accent);
}

.ed-select,
.ed-input,
.ed-textarea {
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-text);
  border-radius: var(--r-sm);
  outline: none;
  font-size: 12.5px;
}

.ed-select {
  height: 28px;
  padding: 0 8px;
}

.ed-input {
  height: 30px;
  padding: 0 10px;
}

.ed-textarea {
  width: 100%;
  padding: 8px 10px;
  resize: vertical;
}

.ed-select:focus,
.ed-input:focus,
.ed-textarea:focus {
  border-color: var(--c-accent);
}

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
  color: var(--c-text-3);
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
  height: 50px;
  width: 88px;
  object-fit: cover;
  border-radius: var(--r-xs);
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
  font-size: 12.5px;
  color: var(--c-text-2);
}

.switch-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}

.switch-item input {
  accent-color: var(--c-accent);
}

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
  background: var(--c-bg);
  flex-shrink: 0;
  font-size: 12px;
}

.meta-counts {
  display: flex;
  gap: 12px;
  color: var(--c-text-3);
}

.footer-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.footer-group label {
  color: var(--c-text-3);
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
  background: var(--c-surface);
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
  background: var(--c-surface);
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
