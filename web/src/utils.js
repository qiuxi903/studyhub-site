export function fmtTime(sec) {
  const s = Math.max(0, Math.floor(Number(sec) || 0))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const ss = s % 60
  const mm = String(m).padStart(2, '0')
  const sss = String(ss).padStart(2, '0')
  return h > 0 ? `${h}:${mm}:${sss}` : `${mm}:${sss}`
}

export function fmtCount(n) {
  const v = Number(n) || 0
  if (v >= 100000000) return (v / 100000000).toFixed(1) + '亿'
  if (v >= 10000) return (v / 10000).toFixed(1) + '万'
  return String(v)
}

export function timeAgo(input) {
  if (!input) return ''
  const t = new Date(input).getTime()
  if (Number.isNaN(t)) return ''
  const diff = Math.max(0, Date.now() - t)
  const min = Math.floor(diff / 60000)
  if (min < 1) return '刚刚'
  if (min < 60) return `${min} 分钟前`
  const h = Math.floor(min / 60)
  if (h < 24) return `${h} 小时前`
  const d = Math.floor(h / 24)
  if (d < 30) return `${d} 天前`
  const date = new Date(t)
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

export function fmtDate(input) {
  if (!input) return ''
  const d = new Date(input)
  if (Number.isNaN(d.getTime())) return ''
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

export function fmtDateTime(input) {
  if (!input) return ''
  const d = new Date(input)
  if (Number.isNaN(d.getTime())) return ''
  return `${fmtDate(d)} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

// ---- 本地播放进度（未登录也能断点续播） ----

const LOCAL_PROGRESS_KEY = 'sh_video_progress_v1'

function readAllLocalProgress() {
  try {
    const raw = JSON.parse(localStorage.getItem(LOCAL_PROGRESS_KEY) || '{}')
    return raw && typeof raw === 'object' ? raw : {}
  } catch {
    return {}
  }
}

export function getLocalProgress(topicId) {
  return readAllLocalProgress()[topicId] || null
}

export function setLocalProgress(topicId, position, duration) {
  try {
    const all = readAllLocalProgress()
    all[topicId] = { position, duration, updatedAt: Date.now() }
    const keys = Object.keys(all)
    if (keys.length > 80) {
      keys.sort((a, b) => (all[a].updatedAt || 0) - (all[b].updatedAt || 0))
      for (const k of keys.slice(0, keys.length - 80)) delete all[k]
    }
    localStorage.setItem(LOCAL_PROGRESS_KEY, JSON.stringify(all))
  } catch {
    /* 存储不可用时忽略 */
  }
}

// ---- 轻量 Markdown 渲染（资料库用，支持标题 / 列表 / 引用 / 粗体 / 行内代码 / 简单 LaTeX） ----

function escapeHtml(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]))
}

function latexToText(src) {
  let s = src
  s = s.replace(/\\left|\\right/g, '')
  for (let i = 0; i < 4 && s.includes('\\frac'); i++) {
    s = s.replace(/\\frac\{([^{}]*)\}\{([^{}]*)\}/g, '($1)/($2)')
  }
  s = s.replace(/\\sqrt\{([^{}]*)\}/g, '√($1)')
  s = s.replace(/\\text\{([^{}]*)\}/g, '$1')
  const rules = [
    [/\\le(?![a-zA-Z])/g, '≤'],
    [/\\ge(?![a-zA-Z])/g, '≥'],
    [/\\ne(?![a-zA-Z])/g, '≠'],
    [/\\pm/g, '±'],
    [/\\times/g, '×'],
    [/\\alpha/g, 'α'],
    [/\\beta/g, 'β'],
    [/\\Delta/g, 'Δ'],
    [/\\pi(?![a-zA-Z])/g, 'π'],
    [/\\sin/g, 'sin'],
    [/\\cos/g, 'cos'],
    [/\\ln/g, 'ln'],
    [/\\cdot/g, '·'],
    [/\\to(?![a-zA-Z])/g, '→'],
    [/\\approx/g, '≈'],
    [/\\infty/g, '∞'],
    [/\\mu/g, 'μ'],
    [/\\sigma/g, 'σ'],
    [/\\varphi/g, 'φ'],
    [/\\,|\s/g, ' '],
  ]
  for (const [re, rep] of rules) s = s.replace(re, rep)
  return s.replace(/[{}]/g, '').trim()
}

function inlineMd(s) {
  let t = escapeHtml(s)
  t = t.replace(/`([^`]+)`/g, '<code>$1</code>')
  t = t.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
  t = t.replace(/\$([^$]+)\$/g, (_, m) => `<span class="math">${escapeHtml(latexToText(m))}</span>`)
  return t
}

export function renderMarkdown(md) {
  const lines = String(md || '').replace(/\r\n/g, '\n').split('\n')
  const out = []
  let i = 0
  const isBlank = (l) => !l.trim()
  const isHeading = (l) => /^#{1,3} /.test(l)
  const isQuote = (l) => /^>\s?/.test(l)
  const isUl = (l) => /^\s*[-*] /.test(l)
  const isOl = (l) => /^\s*\d+\.\s/.test(l)
  while (i < lines.length) {
    const line = lines[i]
    if (isBlank(line)) {
      i++
      continue
    }
    if (isHeading(line)) {
      const m = line.match(/^(#{1,3}) (.*)$/)
      const level = m[1].length
      out.push(`<h${level}>${inlineMd(m[2])}</h${level}>`)
      i++
      continue
    }
    if (isQuote(line)) {
      const buf = []
      while (i < lines.length && isQuote(lines[i])) {
        buf.push(inlineMd(lines[i].replace(/^>\s?/, '')))
        i++
      }
      out.push(`<blockquote>${buf.join('<br/>')}</blockquote>`)
      continue
    }
    if (isUl(line)) {
      const buf = []
      while (i < lines.length && isUl(lines[i])) {
        buf.push(`<li>${inlineMd(lines[i].replace(/^\s*[-*] /, ''))}</li>`)
        i++
      }
      out.push(`<ul>${buf.join('')}</ul>`)
      continue
    }
    if (isOl(line)) {
      const buf = []
      while (i < lines.length && isOl(lines[i])) {
        buf.push(`<li>${inlineMd(lines[i].replace(/^\s*\d+\.\s/, ''))}</li>`)
        i++
      }
      out.push(`<ol>${buf.join('')}</ol>`)
      continue
    }
    const buf = []
    while (i < lines.length && !isBlank(lines[i]) && !isHeading(lines[i]) && !isQuote(lines[i]) && !isUl(lines[i]) && !isOl(lines[i])) {
      buf.push(inlineMd(lines[i]))
      i++
    }
    out.push(`<p>${buf.join('<br/>')}</p>`)
  }
  return out.join('\n')
}
