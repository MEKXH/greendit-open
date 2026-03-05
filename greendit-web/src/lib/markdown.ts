import { marked } from 'marked'
import DOMPurify from 'dompurify'
import hljs from 'highlight.js/lib/core'
import { componentLogger } from '@/utils/logger'

// 导入常用语言
import javascript from 'highlight.js/lib/languages/javascript'
import typescript from 'highlight.js/lib/languages/typescript'
import css from 'highlight.js/lib/languages/css'
import html from 'highlight.js/lib/languages/xml'
import json from 'highlight.js/lib/languages/json'
import bash from 'highlight.js/lib/languages/bash'
import python from 'highlight.js/lib/languages/python'
import java from 'highlight.js/lib/languages/java'

// 注册语言 - Only runs once when module is imported
hljs.registerLanguage('javascript', javascript)
hljs.registerLanguage('js', javascript)
hljs.registerLanguage('typescript', typescript)
hljs.registerLanguage('ts', typescript)
hljs.registerLanguage('css', css)
hljs.registerLanguage('html', html)
hljs.registerLanguage('xml', html)
hljs.registerLanguage('json', json)
hljs.registerLanguage('bash', bash)
hljs.registerLanguage('sh', bash)
hljs.registerLanguage('shell', bash)
hljs.registerLanguage('python', python)
hljs.registerLanguage('py', python)
hljs.registerLanguage('java', java)

// Optimization: Removed debug logging of registered languages to reduce startup noise

// Optimization: Create renderer once and reuse it
const renderer = new marked.Renderer()

renderer.code = ({ text, lang }: { text: string; lang?: string }) => {
  // Optimization: Removed debug logging for every code block to improve performance

  const validLang = !!(lang && hljs.getLanguage(lang))

  if (validLang) {
    try {
      // text is raw code (unescaped)
      const highlighted = hljs.highlight(text, { language: lang }).value
      return `
      <div class="code-block-wrapper relative group my-4">
        <button class="copy-code-btn absolute top-2 right-2 p-1.5 rounded-md bg-muted/80 hover:bg-muted text-muted-foreground opacity-0 group-hover:opacity-100 focus:opacity-100 focus-visible:opacity-100 transition-opacity z-10" aria-label="复制代码" title="复制代码">
          <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-copy pointer-events-none"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>
        </button>
        <pre class="hljs"><code class="hljs language-${lang}">${highlighted}</code></pre>
      </div>`
    } catch (err) {
      componentLogger.warn('Highlight.js error for language', { metadata: { lang } }, err)
    }
  }

  // Fallback to plain text (must be escaped for HTML output)
  // Optimization: Removed highlightAuto() to avoid expensive O(N) detection on every code block
  const escaped = text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')

  const languageClass = validLang ? `language-${lang}` : ''
  return `
    <div class="code-block-wrapper relative group my-4">
      <button class="copy-code-btn absolute top-2 right-2 p-1.5 rounded-md bg-muted/80 hover:bg-muted text-muted-foreground opacity-0 group-hover:opacity-100 focus:opacity-100 focus-visible:opacity-100 transition-opacity z-10" aria-label="复制代码" title="复制代码">
        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-copy pointer-events-none"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>
      </button>
      <pre class="hljs"><code class="hljs ${languageClass}">${escaped}</code></pre>
    </div>`
}

// Optimization: Cache rendered markdown to prevent expensive re-parsing
const markdownCache = new Map<string, string>()
// Increased from 100 to 1000 to better support extended browsing sessions without cache thrashing
const MAX_CACHE_SIZE = 1000

/**
 * Renders markdown content to HTML string with syntax highlighting and sanitization.
 * Uses singleton renderer and highlight.js instance for performance.
 * Caches results to optimize frequent re-renders (e.g. in virtual lists or component toggles).
 */
export function renderMarkdown(content: string): string {
  // Check cache first
  if (markdownCache.has(content)) {
    // LRU: Refresh the key by deleting and re-setting
    const cached = markdownCache.get(content)!
    markdownCache.delete(content)
    markdownCache.set(content, cached)
    return cached
  }

  try {
    // 基础的marked解析
    let result = marked.parse(content, {
      breaks: true,
      gfm: true,
      renderer // reuse the singleton renderer
    }) as string

    // Sanitize the result to prevent XSS
    // 允许 button 标签和 class 属性，以便显示复制按钮
    const sanitized = DOMPurify.sanitize(result, {
      ADD_TAGS: ['button'],
      ADD_ATTR: ['class', 'aria-label', 'title', 'xmlns', 'viewBox', 'fill', 'stroke', 'stroke-width', 'stroke-linecap', 'stroke-linejoin', 'width', 'height', 'd', 'x', 'y', 'rx', 'ry']
    })

    // Update cache
    if (markdownCache.size >= MAX_CACHE_SIZE) {
      // Remove the oldest item (first in Map)
      const firstKey = markdownCache.keys().next().value
      if (firstKey !== undefined) {
        markdownCache.delete(firstKey)
      }
    }
    markdownCache.set(content, sanitized)

    return sanitized

  } catch (err) {
    componentLogger.error('Marked parsing error', undefined, err)
    // 如果Markdown解析失败，回退到纯文本显示
    return `<div style="white-space: pre-wrap;">${content}</div>`
  }
}
