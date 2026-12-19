// 为每个知识点匹配一个可播放的哔哩哔哩视频，写入 server/content/bili-map.json
// 用法：node tools/fetch-bili.mjs [--only=topic-id] [--limit=N]
// 说明：已存在的映射会自动跳过；带 buvid 指纹 cookie、串行 + 随机间隔，避免触发 B 站风控（-412）。
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const content = JSON.parse(fs.readFileSync(path.join(root, 'server', 'content', 'content.json'), 'utf8'))
const outPath = path.join(root, 'server', 'content', 'bili-map.json')

const args = Object.fromEntries(process.argv.slice(2).map((a) => a.replace(/^--/, '').split('=')).map(([k, v]) => [k, v ?? true]))
const UA = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36'

let COOKIE = ''
async function initCookie() {
  try {
    const r = await fetch('https://api.bilibili.com/x/frontend/finger/spi', { headers: { 'User-Agent': UA, Referer: 'https://www.bilibili.com/' } })
    const j = await r.json()
    if (j && j.code === 0 && j.data) COOKIE = `buvid3=${j.data.b_3}; buvid4=${j.data.b_4}`
  } catch {
    /* ignore */
  }
}
function buildHeaders() {
  const h = { 'User-Agent': UA, Referer: 'https://www.bilibili.com/', Origin: 'https://www.bilibili.com', Accept: 'application/json, text/plain, */*' }
  if (COOKIE) h.Cookie = COOKIE
  return h
}

const SUBJ_WORD = {
  chinese: '语文', math: '数学', physics: '物理', chemistry: '化学', biology: '生物',
  english: '英语', politics: '政治', history: '历史', geography: '地理', method: '学习方法',
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function getJSON(url, tries = 5) {
  let lastErr
  for (let i = 0; i < tries; i++) {
    try {
      const res = await fetch(url, { headers: buildHeaders() })
      if (res.status === 412) {
        await sleep(5000 * (i + 1))
        lastErr = new Error('HTTP 412')
        continue
      }
      if (!res.ok) throw new Error('HTTP ' + res.status)
      const text = await res.text()
      let data
      try {
        data = JSON.parse(text)
      } catch {
        await sleep(5000 * (i + 1))
        lastErr = new Error('non-json response (risk control)')
        continue
      }
      if (data.code === 0) return data
      if (data.code === -412 || data.code === -799 || data.code === -509) {
        await sleep(5000 * (i + 1))
        lastErr = new Error(`bilibili code ${data.code}: ${data.message}`)
        continue
      }
      throw new Error(`bilibili code ${data.code}: ${data.message}`)
    } catch (e) {
      lastErr = e
      await sleep(1200 * (i + 1))
    }
  }
  throw lastErr
}

function stripHtml(s) {
  return String(s || '')
    .replace(/<[^>]+>/g, '')
    .replace(/&amp;/g, '&')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
}

function parseDur(str) {
  const p = String(str || '0:0').split(':').map(Number)
  if (p.length === 3) return p[0] * 3600 + p[1] * 60 + p[2]
  if (p.length === 2) return p[0] * 60 + p[1]
  return p[0] || 0
}

function scoreVideo(v, topic, subWord) {
  const title = stripHtml(v.title)
  let score = 0
  if (title.includes(topic.name)) score += 4
  if (/高中|高考|知识点|精讲|讲解|教程|复习|基础|技巧|方法|考点|速记|突破|入门/.test(title)) score += 2
  if (subWord && title.includes(subWord)) score += 2
  if (/广告|直播|带货|抽奖|宣传|综艺|官方账号/.test(title)) score -= 6
  const dur = parseDur(v.duration)
  if (dur >= 180 && dur <= 2400) score += 3
  else if (dur >= 60 && dur <= 3600) score += 1
  else score -= 2
  const play = Number(v.play) || 0
  if (play > 200000) score += 2
  else if (play > 20000) score += 1
  if (/合集|全集|100集|大全/.test(title)) score -= 1
  if (/高中|高考/.test(title)) score += 2
  if (/中考|初中|小学|中职|职高|幼儿/.test(title)) score -= 3
  return score
}

async function pickForTopic(topic) {
  const subWord = SUBJ_WORD[topic.subject] || ''
  const kw = topic.subject === 'method' ? `${topic.name} 学习方法 技巧` : `高中${subWord} ${topic.name}`
  // 使用 all/v2 聚合搜索接口（type 接口在连续请求后容易触发 -412 风控）
  const searchUrl = `https://api.bilibili.com/x/web-interface/search/all/v2?keyword=${encodeURIComponent(kw)}`
  const s = await getJSON(searchUrl)
  const groups = (s.data && s.data.result) || []
  let results = []
  for (const g of groups) {
    if (g && g.result_type === 'video' && Array.isArray(g.data) && g.data.length) results = g.data
  }
  if (!results.length) throw new Error('no search result')
  const ranked = results
    .map((v) => ({ v, score: scoreVideo(v, topic, subWord) }))
    .sort((a, b) => b.score - a.score)
    .slice(0, 8)

  for (const { v } of ranked) {
    const bvid = v.bvid
    if (!/^BV[0-9A-Za-z]{10}$/.test(bvid)) continue
    try {
      const viewRes = await getJSON(`https://api.bilibili.com/x/web-interface/view?bvid=${bvid}`)
      const d = viewRes.data
      const cid = d.cid || (d.pages && d.pages[0] && d.pages[0].cid)
      if (!cid || !d.duration) continue
      const playRes = await getJSON(`https://api.bilibili.com/x/player/playurl?bvid=${bvid}&cid=${cid}&qn=32&fnval=0&platform=html5&high_quality=1`)
      const durl = playRes.data && playRes.data.durl
      if (!durl || !durl.length || !durl[0].url) continue
      // 多 P 视频的 view.duration 是全部 P 的总时长，这里以实际可播放流的时长为准
      const streamSec = durl[0].length ? Math.round(durl[0].length / 1000) : 0
      const pageInfo = (d.pages || []).find((p) => p.cid === cid)
      const realDur = streamSec || (pageInfo && pageInfo.duration) || Number(d.duration)
      await sleep(260)
      return {
        bvid,
        cid,
        title: stripHtml(d.title),
        author: (d.owner && d.owner.name) || '',
        duration: realDur,
        pic: String(d.pic || '').replace(/^http:/, 'https:'),
        url: `https://www.bilibili.com/video/${bvid}`,
        quality: playRes.data.quality || 0,
        searchedBy: kw,
      }
    } catch {
      await sleep(300)
    }
  }
  throw new Error('no playable candidate')
}

const only = args.only ? String(args.only) : ''
const limit = args.limit ? Number(args.limit) : 0
let topics = content.topics
if (only) topics = topics.filter((t) => t.id === only)
if (limit) topics = topics.slice(0, limit)

let map = {}
if (fs.existsSync(outPath)) {
  try {
    const prev = JSON.parse(fs.readFileSync(outPath, 'utf8'))
    map = prev.topics || {}
  } catch {
    map = {}
  }
}

// 先把已有映射落盘（保护已抓取结果），再补缺失的
const save = () => fs.writeFileSync(outPath, JSON.stringify({ generatedAt: new Date().toISOString(), count: Object.keys(map).length, topics: map }, null, 2))

await initCookie()
let ok = 0
let failed = []

for (let idx = 0; idx < topics.length; idx++) {
  const t = topics[idx]
  if (map[t.id] && map[t.id].bvid && map[t.id].cid) {
    ok++
    continue
  }
  try {
    const rec = await pickForTopic(t)
    map[t.id] = rec
    ok++
    save()
    console.log(`[${idx + 1}/${topics.length}] ${t.subject}/${t.name} -> ${rec.bvid} | ${rec.title.slice(0, 30)} | ${rec.author} | ${Math.round(rec.duration / 60)}min`)
  } catch (e) {
    failed.push({ id: t.id, name: t.name, err: String(e.message || e) })
    console.log(`[${idx + 1}/${topics.length}] FAIL ${t.subject}/${t.name}: ${e.message}`)
    if (String(e.message).includes('412') || String(e.message).includes('risk')) {
      console.log('... 触发风控，暂停 20 秒')
      await sleep(20000)
    }
  }
  await sleep(1100 + Math.random() * 600)
}

save()
console.log(`\nDONE: mapped ${Object.keys(map).length}/${content.topics.length}, ok=${ok}, failed=${failed.length}`)
if (failed.length) console.log('failed:', JSON.stringify(failed, null, 2))
