import { marked, Renderer } from 'marked'
import hljs from 'highlight.js'
import katex from 'katex'

const languageAliases = {
  golang: 'go',
  js: 'javascript',
  ts: 'typescript',
  shell: 'bash',
  sh: 'bash',
  zsh: 'bash',
  vue: 'xml',
  html: 'xml',
  yml: 'yaml',
  md: 'markdown',
}

export const escapeHtml = (value = '') => {
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

const normalizeLanguage = (language = '') => {
  const firstToken = language.trim().split(/\s+/)[0].toLowerCase()
  return languageAliases[firstToken] || firstToken
}

const guessLanguage = (code = '') => {
  const goSignals = [
    /\bpackage\s+\w+/,
    /\bfunc\s+\w+\s*\(/,
    /\bfmt\.\w+\(/,
    /\bimport\s+\(?\s*"/,
    /:=/,
  ]
  if (goSignals.filter((pattern) => pattern.test(code)).length >= 2) {
    return 'go'
  }
  return ''
}

const highlightCode = (code = '', rawLanguage = '') => {
  const language = normalizeLanguage(rawLanguage) || guessLanguage(code)

  if (language && hljs.getLanguage(language)) {
    return {
      language,
      html: hljs.highlight(code, { language, ignoreIllegals: true }).value,
    }
  }

  const auto = hljs.highlightAuto(code, [
    'go',
    'javascript',
    'typescript',
    'bash',
    'json',
    'css',
    'xml',
    'python',
    'java',
    'sql',
    'yaml',
    'markdown',
  ])

  return {
    language: auto.language || 'text',
    html: auto.relevance > 0 ? auto.value : escapeHtml(code),
  }
}

const renderMath = (content = '') => {
  const placeholders = []
  let protectedContent = content.replace(/```[\s\S]*?```/g, (match) => {
    const token = `@@CODE_BLOCK_${placeholders.length}@@`
    placeholders.push(match)
    return token
  })

  protectedContent = protectedContent.replace(/`[^`\n]+`/g, (match) => {
    const token = `@@INLINE_CODE_${placeholders.length}@@`
    placeholders.push(match)
    return token
  })

  protectedContent = protectedContent.replace(/\$\$([\s\S]+?)\$\$/g, (_, formula) => {
    try {
      return katex.renderToString(formula.trim(), {
        displayMode: true,
        throwOnError: false,
      })
    } catch {
      return `$$${formula}$$`
    }
  })

  protectedContent = protectedContent.replace(/(?<!\$)\$([^\n$]+?)\$(?!\$)/g, (_, formula) => {
    try {
      return katex.renderToString(formula.trim(), {
        displayMode: false,
        throwOnError: false,
      })
    } catch {
      return `$${formula}$`
    }
  })

  return protectedContent.replace(/@@(?:CODE_BLOCK|INLINE_CODE)_(\d+)@@/g, (_, index) => {
    return placeholders[Number(index)] || ''
  })
}

export function createBlogRenderer() {
  const renderer = new Renderer()
  let headingSeq = 0

  renderer.heading = ({ tokens, depth }) => {
    const innerHtml = marked.Parser.parseInline(tokens)
    const id = `sec-${headingSeq++}`
    if (depth >= 2 && depth <= 4) {
      return `<h${depth} id="${id}">${innerHtml}<a class="md-anchor" href="#${id}" aria-label="章节链接">#</a></h${depth}>`
    }
    return `<h${depth} id="${id}">${innerHtml}</h${depth}>`
  }

  renderer.code = ({ text, lang }) => {
    const highlighted = highlightCode(text, lang)
    const displayLang = escapeHtml((rawLangLabel(lang) || highlighted.language || 'code').toUpperCase())
    const encodedRaw = encodeURIComponent(text)
    const lineCount = text.split('\n').length
    const isLong = lineCount > 16 || text.length > 900
    const collapseClasses = isLong ? ' is-collapsible is-collapsed' : ''

    return `<div class="md-code-block${collapseClasses}">
      <div class="md-code-header">
        <div class="md-code-dots">
          <span></span><span></span><span></span>
          <em class="md-code-lang">${displayLang}</em>
        </div>
        <div class="md-code-actions">
          <button type="button" class="md-code-copy" data-copy-code="${encodedRaw}">复制</button>
        </div>
      </div>
      <div class="md-code-body">
        <pre><code class="hljs language-${escapeHtml(highlighted.language)}">${highlighted.html}</code></pre>
      </div>
      <div class="md-code-expand-mask">
        <button type="button" class="md-code-expand-btn" data-toggle-code="1">展开全部 (${lineCount} 行) ▾</button>
      </div>
    </div>`
  }

  renderer.image = ({ href, title, text }) => {
    const alt = escapeHtml(text || '')
    const titleAttr = title ? ` title="${escapeHtml(title)}"` : ''
    return `<img src="${escapeHtml(href)}" alt="${alt}"${titleAttr} loading="lazy" data-zoomable="1" />`
  }

  return renderer
}

function rawLangLabel(lang = '') {
  return lang.trim().split(/\s+/)[0] || ''
}

export const renderMarkdown = (content = '', options = {}) => {
  if (!content) return ''
  const renderedContent = renderMath(content)
  return marked.parse(renderedContent, {
    renderer: options.renderer || createBlogRenderer(),
  })
}
