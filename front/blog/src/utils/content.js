export function stripMarkdown(content = '') {
  if (!content) return ''
  return content
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/`([^`]+)`/g, '$1')
    .replace(/!\[[^\]]*]\([^)]+\)/g, ' ')
    .replace(/\[([^\]]+)]\([^)]+\)/g, '$1')
    .replace(/\$\$([\s\S]*?)\$\$/g, (_, m) => cleanMathSnippet(m))
    .replace(/\$([^$\n]+?)\$/g, (_, m) => cleanMathSnippet(m))
    .replace(/^#{1,6}\s+/gm, '')
    .replace(/<[^>]+>/g, ' ')
    .replace(/(\*\*|__|\*|~~)/g, '')
    .replace(/[>|]/g, ' ')
    .replace(/\n+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

function cleanMathSnippet(expr = '') {
  return expr
    .replace(/\\(c|l|v|d)?dots/g, '…')
    .replace(/\\times/g, '×')
    .replace(/\\cdot/g, '·')
    .replace(/\\le(q)?/g, '≤')
    .replace(/\\ge(q)?/g, '≥')
    .replace(/\\ne(q)?/g, '≠')
    .replace(/\\infty/g, '∞')
    .replace(/\\to|\\rightarrow/g, '→')
    .replace(/\\[a-zA-Z]+/g, ' ')
    .replace(/[{}]/g, '')
    .trim()
}

export function extractExcerpt(nodeOrContent, maxLength = 120) {
  if (nodeOrContent && typeof nodeOrContent === 'object') {
    if (nodeOrContent.summary && nodeOrContent.summary.trim()) {
      const cleanSummary = stripMarkdown(nodeOrContent.summary.trim())
      if (cleanSummary.length <= maxLength) return cleanSummary
      return `${cleanSummary.slice(0, maxLength).trim()}...`
    }
    nodeOrContent = nodeOrContent.content || ''
  }
  const plainText = stripMarkdown(String(nodeOrContent || ''))
  if (!plainText) return '暂无摘要，点击阅读全文了解详情。'
  if (plainText.length <= maxLength) return plainText
  return `${plainText.slice(0, maxLength).trim()}...`
}

export function getWordCount(nodeOrContent) {
  if (nodeOrContent && typeof nodeOrContent === 'object') {
    if (typeof nodeOrContent.word_count === 'number' && nodeOrContent.word_count > 0) {
      return nodeOrContent.word_count
    }
    nodeOrContent = nodeOrContent.content || nodeOrContent.summary || ''
  }
  const plain = stripMarkdown(String(nodeOrContent || ''))
  return plain.replace(/\s/g, '').length
}

export function formatWordCount(words = 0) {
  if (words >= 1000) {
    return `${(words / 1000).toFixed(1)}k 字`
  }
  return `${Math.max(1, words)} 字`
}

export function estimateReadingMinutes(nodeOrContent) {
  const words = getWordCount(nodeOrContent)
  return Math.max(1, Math.ceil(words / 320))
}

export function extractFirstImageUrl(markdown = '') {
  const match = markdown.match(/!\[[^\]]*]\(([^)\s]+)(?:\s+"[^"]*")?\)/)
  return match ? match[1].trim() : ''
}

export function hashToIndex(str = '', modulo = 4) {
  let h = 2166136261
  for (let i = 0; i < str.length; i++) {
    h ^= str.charCodeAt(i)
    h = Math.imul(h, 16777619)
  }
  return Math.abs(h) % modulo
}

export function formatDate(value, options = {}) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    ...options,
  })
    .format(date)
    .replace(/\//g, '-')
}

export function formatMonthDay(value) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${m}-${d}`
}

export function countArticles(node) {
  if (!node) return 0
  const selfCount =
    node.type === 1 && !['home', 'friends', 'about', 'shelf'].includes(node.slug) ? 1 : 0
  const childCount = Array.isArray(node.children)
    ? node.children.reduce((sum, child) => sum + countArticles(child), 0)
    : 0
  return selfCount + childCount
}

export function flattenArticles(nodes = [], parentTitle = '') {
  const articles = []
  nodes.forEach((node) => {
    if (node.type === 1 && !['home', 'friends', 'about', 'shelf'].includes(node.slug)) {
      articles.push({
        ...node,
        parent_title: parentTitle,
      })
    }
    if (Array.isArray(node.children) && node.children.length > 0) {
      articles.push(
        ...flattenArticles(node.children, node.type === 2 ? node.title : parentTitle),
      )
    }
  })
  return articles
}
