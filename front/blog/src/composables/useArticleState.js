import { ref } from 'vue'

// Shared reactive bridge between NodeDetail, LeftSidebar, and SiteHeader
const activeNode = ref(null)
const tocItems = ref([])
const activeHeadingId = ref('')
const activeHeadingText = ref('')
const readHeadings = ref(new Set())

export function useArticleState() {
  function setArticle(node, toc = []) {
    activeNode.value = node
    tocItems.value = toc
    activeHeadingId.value = toc[0]?.id || ''
    activeHeadingText.value = toc[0]?.text || ''
    readHeadings.value = new Set()
  }

  function setActiveHeading(id, text = '') {
    activeHeadingId.value = id
    if (text) activeHeadingText.value = text
    // Mark preceding headings as read
    const nextSet = new Set()
    for (const item of tocItems.value) {
      if (item.id === id) break
      nextSet.add(item.id)
    }
    readHeadings.value = nextSet
  }

  function clearArticle() {
    activeNode.value = null
    tocItems.value = []
    activeHeadingId.value = ''
    activeHeadingText.value = ''
    readHeadings.value = new Set()
  }

  function scrollToHeading(id) {
    const el = document.getElementById(id)
    if (el) {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  }

  return {
    activeNode,
    tocItems,
    activeHeadingId,
    activeHeadingText,
    readHeadings,
    setArticle,
    setActiveHeading,
    clearArticle,
    scrollToHeading,
  }
}
