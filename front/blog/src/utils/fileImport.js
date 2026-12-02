export const importFileAccept = '.md,.markdown,.txt,.text,.docx'

const textExtensions = new Set(['.md', '.markdown', '.txt', '.text'])
const markdownExtensions = new Set(['.md', '.markdown'])

const getExtension = (filename = '') => {
  const lastDotIndex = filename.lastIndexOf('.')
  return lastDotIndex >= 0 ? filename.slice(lastDotIndex).toLowerCase() : ''
}

const getBaseName = (filename = '') => {
  const slashIndex = Math.max(filename.lastIndexOf('/'), filename.lastIndexOf('\\'))
  const name = slashIndex >= 0 ? filename.slice(slashIndex + 1) : filename
  const dotIndex = name.lastIndexOf('.')
  return dotIndex > 0 ? name.slice(0, dotIndex) : name
}

const stripWrappingQuotes = (value) => value.replace(/^['"]|['"]$/g, '')

const normalizeText = (value) => value.replace(/^\uFEFF/, '').replace(/\r\n?/g, '\n')

const countReplacementChars = (value) => (value.match(/\uFFFD/g) || []).length

const decodeText = (arrayBuffer) => {
  const utf8 = new TextDecoder('utf-8').decode(arrayBuffer)
  const utf8Score = countReplacementChars(utf8)

  if (utf8Score === 0) {
    return normalizeText(utf8)
  }

  try {
    const gb18030 = new TextDecoder('gb18030').decode(arrayBuffer)
    return normalizeText(countReplacementChars(gb18030) < utf8Score ? gb18030 : utf8)
  } catch {
    return normalizeText(utf8)
  }
}

const parseSimpleFrontmatter = (markdown) => {
  const frontmatterMatch = markdown.match(/^---\s*\n([\s\S]*?)\n---\s*(?:\n|$)/)

  if (!frontmatterMatch) {
    return {
      content: markdown,
      meta: {},
    }
  }

  const meta = {}
  frontmatterMatch[1].split('\n').forEach((line) => {
    const match = line.match(/^([A-Za-z0-9_-]+):\s*(.*)$/)

    if (match) {
      meta[match[1].toLowerCase()] = stripWrappingQuotes(match[2].trim())
    }
  })

  return {
    content: markdown.slice(frontmatterMatch[0].length),
    meta,
  }
}

const inferTitleFromMarkdown = (content, fallbackTitle) => {
  const headingMatch = content.match(/^#\s+(.+?)\s*#*\s*$/m)
  return headingMatch?.[1]?.trim() || fallbackTitle
}

const normalizeImportedContent = (content) => normalizeText(content).replace(/\n{3,}/g, '\n\n').trim()

const importMarkdownFile = async (file, extension) => {
  const arrayBuffer = await file.arrayBuffer()
  const rawText = decodeText(arrayBuffer)
  const { content, meta } = markdownExtensions.has(extension)
    ? parseSimpleFrontmatter(rawText)
    : { content: rawText, meta: {} }
  const normalizedContent = normalizeImportedContent(content)
  const fallbackTitle = getBaseName(file.name)

  return {
    content: normalizedContent,
    title: meta.title || inferTitleFromMarkdown(normalizedContent, fallbackTitle),
    slug: meta.slug || '',
    cover: meta.cover || '',
    status: meta.status || '',
    visibility: meta.visibility || '',
    warnings: [],
  }
}

const loadMammoth = async () => {
  const module = await import('mammoth/mammoth.browser.js')
  return module.default || module
}

const importDocxFile = async (file) => {
  const mammoth = await loadMammoth()
  const arrayBuffer = await file.arrayBuffer()
  const result = await mammoth.convertToMarkdown({ arrayBuffer })
  const content = normalizeImportedContent(result.value || '')

  return {
    content,
    title: inferTitleFromMarkdown(content, getBaseName(file.name)),
    slug: '',
    cover: '',
    status: '',
    visibility: '',
    warnings: (result.messages || []).map((message) => message.message).filter(Boolean),
  }
}

const getExtensionFromMime = (mimeType = '') => {
  switch (mimeType) {
    case 'text/markdown':
      return '.md'
    case 'text/plain':
      return '.txt'
    case 'application/vnd.openxmlformats-officedocument.wordprocessingml.document':
      return '.docx'
    default:
      return ''
  }
}

export const importBlogFile = async (file) => {
  const extension = getExtension(file.name) || getExtensionFromMime(file.type)

  if (textExtensions.has(extension)) {
    return importMarkdownFile(file, extension)
  }

  if (extension === '.docx') {
    return importDocxFile(file)
  }

  if (extension === '.doc') {
    throw new Error('暂不支持旧版 .doc 文件，请先另存为 .docx、.md 或 .txt 后再导入。')
  }

  throw new Error('暂不支持该文件类型，请选择 Markdown、TXT 或 Word .docx 文件。')
}
