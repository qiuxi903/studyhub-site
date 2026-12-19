// 后端 API 回归测试：node tools/verify-api.mjs [baseUrl]
// 覆盖：内容 / 会话 / 认证 / 学习画像 / 云端设置 / 收藏夹 / 进度 / 笔记 / 要点掌握 /
//      评论（回复·编辑·删除·点赞·举报）/ 错题本 / 判分 / 资料下载 / 番茄钟 / 学习报告 /
//      站内信 / 反馈 / 管理后台（概览·用户·评论·公告·消息·反馈·举报·设置·内容·日志·维护模式）。
const BASE = process.argv[2] || 'http://127.0.0.1:18090'
const APP_UA = 'Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/126 Mobile Safari/537.36 StudyHubApp/1.1.0'

let pass = 0
let fail = 0
const failures = []
function check(name, cond, extra = '') {
  if (cond) {
    pass++
    console.log(`  ok   ${name}`)
  } else {
    fail++
    failures.push(name)
    console.log(`  FAIL ${name} ${extra}`)
  }
}

async function req(path, { method = 'GET', body, token, raw = false, ua, cookie } = {}) {
  const headers = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (token) headers.Authorization = 'Bearer ' + token
  if (ua) headers['User-Agent'] = ua
  if (cookie) headers.Cookie = cookie
  const res = await fetch(BASE + path, { method, headers, body: body !== undefined ? JSON.stringify(body) : undefined })
  const ct = res.headers.get('content-type') || ''
  const data = ct.includes('application/json') ? await res.json().catch(() => null) : raw ? await res.text() : null
  return { status: res.status, data, headers: res.headers }
}

const rand = Math.random().toString(36).slice(2, 8)
let admin = null // { token, id, username }

// 站点没有管理员时，第一个注册的用户自动成为管理员；这里用一个固定账号承接。
async function ensureAdmin() {
  const creds = { username: 'admin_test', password: 'admin123456' }
  let r = await req('/api/auth/login', { method: 'POST', body: creds })
  if (r.status !== 200) r = await req('/api/auth/register', { method: 'POST', body: { ...creds, nickname: '测试管理员' } })
  if (r.status === 200 || r.status === 201) {
    if (r.data.user.role === 'admin') admin = { token: r.data.token, id: r.data.user.id, username: 'admin_test', password: creds.password }
  }
}

console.log('== 内容接口 ==')
{
  const r = await req('/api/health')
  check('GET /api/health', r.status === 200 && r.data.ok === true)
}
{
  const r = await req('/api/home')
  check('GET /api/home 内容完整', r.status === 200 && r.data.subjects.length === 10 && r.data.topics === undefined && r.data.stats.topics === 101 && r.data.ads.length === 4)
  check('home 含物理/生物拓展词条', r.data.subjects.find((s) => s.id === 'physics').extra.length === 6 && r.data.subjects.find((s) => s.id === 'biology').extra.length === 8)
  const allTopics = r.data.subjects.flatMap((s) => [...s.topics, ...s.extra])
  const biliTopics = allTopics.filter((t) => t.videoSource === 'bilibili')
  check(`全部 101 个知识点均绑定 B 站视频（${biliTopics.length}/${allTopics.length}）`, allTopics.length === 101 && biliTopics.length === allTopics.length && biliTopics.every((t) => t.video === '/api/stream/bili/' + t.bvid && /^BV[0-9A-Za-z]{10}$/.test(t.bvid) && t.videoUrl === 'https://www.bilibili.com/video/' + t.bvid && t.videoTitle && t.duration > 0))
  check('要点为对象结构 {text,t}', allTopics.every((t) => t.points.every((p) => typeof p.text === 'string')))
}
{
  const r = await req('/api/subjects')
  check('GET /api/subjects', r.status === 200 && r.data.subjects.length === 10)
}
{
  const r = await req('/api/subjects/math')
  check('GET /api/subjects/math', r.status === 200 && r.data.subject.topics.length === 10)
  const nf = await req('/api/subjects/nope')
  check('GET 不存在学科 -> 404', nf.status === 404 && nf.data.code === 'not_found')
}
{
  const r = await req('/api/topics?subject=physics&grade=grade1&size=5&page=1')
  check('GET /api/topics 过滤分页', r.status === 200 && r.data.items.length === 5 && r.data.total > 5 && r.data.hasMore === true)
  const r2 = await req('/api/topics?q=' + encodeURIComponent('导数') + '&sort=views')
  check('GET /api/topics 搜索+排序', r2.status === 200 && r2.data.items.length >= 1 && r2.data.items[0].name.includes('导数'))
}
{
  const r = await req('/api/topics/math-daoshu')
  const t = r.data.topic
  check('GET /api/topics/math-daoshu', r.status === 200 && t.name === '导数' && t.points.length === 4 && t.subjectName === '数学知识')
  check('topic 详情含 相关推荐/题目/广告', r.data.related.length > 0 && r.data.quizzes.length >= 1 && r.data.ads.length >= 1)
  check('topic 视频地址为本站代理或本地 media', (t.video.startsWith('/api/stream/bili/BV') || t.video.startsWith('/media/video-')) && t.duration >= 5)
  check('topic 含视频来源字段', t.videoSource === 'bilibili' ? (t.video === '/api/stream/bili/' + t.bvid && t.videoUrl.startsWith('https://www.bilibili.com/video/BV') && !!t.videoTitle && !!t.videoAuthor) : t.videoSource === 'local')
  check('topic 详情含笔记/掌握/评论数字段', 'note' in r.data && Array.isArray(r.data.mastery) && typeof r.data.commentCount === 'number' && typeof r.data.favCount === 'number')
  const nf = await req('/api/topics/nope')
  check('GET 不存在知识点 -> 404', nf.status === 404)
}
{
  const bt = (await req('/api/topics/chinese-wenyan')).data.topic
  check('文言文阅读为 B 站视频', bt.videoSource === 'bilibili' && bt.video.startsWith('/api/stream/bili/') && bt.videoUrl.includes('bilibili.com/video/'))
}
{
  const r = await req('/api/search?q=' + encodeURIComponent('导数'))
  check('GET /api/search', r.status === 200 && r.data.topics.length >= 1 && r.data.total >= 1)
  const empty = await req('/api/search')
  check('空搜索返回空结果', empty.status === 200 && empty.data.total === undefined && empty.data.topics.length === 0)
}
{
  const r = await req('/api/grades')
  check('GET /api/grades', r.status === 200 && r.data.grades.length === 4 && r.data.grades[0].count > 0)
  const g = await req('/api/grades/grade1')
  check('GET /api/grades/grade1', g.status === 200 && g.data.groups.length >= 8 && g.data.total > 0)
  const gk = await req('/api/grades/gaokao')
  check('GET /api/grades/gaokao', gk.status === 200 && gk.data.groups.length >= 8)
  const nf = await req('/api/grades/nope')
  check('GET 不存在专题 -> 404', nf.status === 404)
}
{
  const r = await req('/api/quizzes?subject=math')
  check('GET /api/quizzes?subject=math', r.status === 200 && r.data.quizzes.length === 5 && r.data.quizzes[0].answer === undefined)
  const all = await req('/api/quizzes')
  check('GET /api/quizzes 全量', all.status === 200 && all.data.total === 30)
}
{
  const r = await req('/api/formulas')
  check('GET /api/formulas', r.status === 200 && r.data.formulas.length === 20 && r.data.categories.length === 4)
  const c = await req('/api/formulas?category=' + encodeURIComponent('物理'))
  check('GET /api/formulas 分类', c.status === 200 && c.data.formulas.length === 8 && c.data.formulas.every((f) => f.category === '物理'))
}
{
  const anon = await req('/api/library')
  check('GET /api/library 匿名', anon.status === 200 && anon.data.docs.length === 6)
  const locked = anon.data.docs.find((d) => d.vip)
  check('VIP 资料对匿名用户锁定', locked.locked === true && locked.vip === true)
  const free = anon.data.docs.find((d) => !d.vip)
  check('免费资料不锁定', free.locked === false)
  const doc = await req('/api/library/' + locked.id)
  check('VIP 资料详情仅返回预览', doc.status === 200 && doc.data.locked === true && doc.data.content === '' && doc.data.preview.length > 20)
  const dl = await req('/api/library/' + locked.id + '/download', { raw: true })
  check('VIP 资料匿名下载 -> 403', dl.status === 403 && dl.data.code === 'vip_required')
  const dlFree = await req('/api/library/doc-math/download', { raw: true })
  check('免费资料匿名下载 -> 200 markdown', dlFree.status === 200 && String(dlFree.data).includes('高中数学公式') && /attachment/.test(dlFree.headers.get('content-disposition') || ''))
}
{
  const r = await req('/api/app/info')
  check('GET /api/app/info 版本来自站点设置', r.status === 200 && /^v\d+\.\d+\.\d+$/.test(r.data.version) && r.data.features.length >= 3)
  check('app/info 指向 APK 下载', r.data.downloadUrl === '/downloads/studyhub-app.apk' && r.data.package === 'com.qiuxi.studyhub' && /KB|MB/.test(r.data.size))
  const apk = await req('/downloads/studyhub-app.apk', { raw: true })
  const buf = Buffer.from(apk.data || '')
  check('GET /downloads/studyhub-app.apk -> 200 APK', apk.status === 200 && apk.headers.get('content-type') === 'application/vnd.android.package-archive' && buf.length > 10000 && buf[0] === 0x50 && buf[1] === 0x4b)
}
{
  const r = await req('/api/site')
  check('GET /api/site 公开设置', r.status === 200 && r.data.app.latest && Array.isArray(r.data.announcements) && r.data.subjects.length === 10 && !('sensitiveWords' in r.data))
  const rc = await req('/api/recommend')
  check('GET /api/recommend 游客推荐', rc.status === 200 && rc.data.items.length === 12 && rc.data.personal === false)
}

console.log('== 管理员引导 ==')
await ensureAdmin()
check('管理员账号可用（首个注册用户自动成为管理员，或已存在）', !!admin)

console.log('== 认证 / 会话 ==')
let user = null
let appToken = ''
const uname = 'u_' + rand
{
  const reg = await req('/api/auth/register', { method: 'POST', body: { username: uname, password: '123456', nickname: '测试同学' } })
  check('POST 注册', reg.status === 201 && reg.data.user && reg.data.token && reg.data.user.nickname === '测试同学' && reg.data.user.role === 'user')
  check('网页会话：Cookie Max-Age = 30 天', /sh_session=/.test(reg.headers.get('set-cookie') || '') && /Max-Age=2592000/.test(reg.headers.get('set-cookie') || ''))
  user = { token: reg.data.token, id: reg.data.user.id }
  const dup = await req('/api/auth/register', { method: 'POST', body: { username: uname, password: '123456' } })
  check('重复注册 -> 409', dup.status === 409 && dup.data.code === 'user_exists')
  const short = await req('/api/auth/register', { method: 'POST', body: { username: 'ab', password: '123456' } })
  check('用户名过短 -> 400', short.status === 400)
  const shortPw = await req('/api/auth/register', { method: 'POST', body: { username: 'x_' + rand, password: '123' } })
  check('密码过短 -> 400', shortPw.status === 400)
  const demo = await req('/api/auth/login', { method: 'POST', body: { username: 'student', password: '123456' } })
  const demo2 = await req('/api/auth/login', { method: 'POST', body: { username: 'vip', password: '123456' } })
  check('示例账号已移除（student / vip 无法登录）', demo.status === 401 && demo2.status === 401)
  const bad = await req('/api/auth/login', { method: 'POST', body: { username: uname, password: 'wrong' } })
  check('错误密码登录 -> 401', bad.status === 401 && bad.data.code === 'bad_credentials')
  const login = await req('/api/auth/login', { method: 'POST', body: { username: uname, password: '123456' } })
  check('登录成功（网页会话 30 天滑动）', login.status === 200 && login.data.session.kind === 'web' && login.data.session.expiresInDays === 30)
  const appLogin = await req('/api/auth/login', { method: 'POST', body: { username: uname, password: '123456' }, ua: APP_UA })
  appToken = appLogin.data && appLogin.data.token
  check('APP 登录：会话永久、Cookie Max-Age = 10 年', appLogin.status === 200 && appLogin.data.session.kind === 'app' && appLogin.data.session.permanent === true && /Max-Age=315360000/.test(appLogin.headers.get('set-cookie') || ''))
  const me = await req('/api/auth/me', { token: user.token })
  check('GET /api/auth/me', me.status === 200 && me.data.user.username === uname && me.data.user.vipActive === false)
  const meAnon = await req('/api/auth/me')
  check('匿名 /auth/me 返回 null', meAnon.status === 200 && meAnon.data.user === null)
  // 本机残留的失效 Bearer token 不应遮蔽仍然有效的 Cookie 会话（旧版本会直接判定未登录）
  const sessionCookie = (reg.headers.get('set-cookie') || '').match(/sh_session=([^;]+)/)
  const stale = sessionCookie
    ? await req('/api/auth/me', { token: 'stale-' + rand, cookie: 'sh_session=' + sessionCookie[1] })
    : { status: 0, data: {} }
  check('失效 Bearer token 回退到有效 Cookie 会话', stale.status === 200 && stale.data.user && stale.data.user.username === uname && stale.data.staleToken === true)
  const staleOnly = await req('/api/auth/me', { token: 'stale-' + rand })
  check('失效 Bearer 且无 Cookie -> 未登录', staleOnly.status === 200 && staleOnly.data.user === null)
}

console.log('== 学习画像 / 云端设置 ==')
{
  const ob = await req('/api/me/onboarding', { method: 'POST', token: user.token, body: { grade: '高二', learning: ['math', 'physics', 'nope'], goals: ['english'] } })
  check('注册后引导：年级 / 在学 / 想学（非法学科被过滤）', ob.status === 200 && ob.data.user.onboarded === true && ob.data.user.grade === '高二' && ob.data.user.learning.join() === 'math,physics' && ob.data.user.goals.join() === 'english')
  const rc = await req('/api/recommend', { token: user.token })
  check('个性化推荐：优先想学 / 在学学科', rc.status === 200 && rc.data.personal === true && rc.data.items.length === 12 && rc.data.items.slice(0, 6).every((i) => ['english', 'math', 'physics'].includes(i.topic.subject)))
  const g0 = await req('/api/me/settings', { token: user.token })
  check('GET 云端设置：首次返回默认值 saved=false', g0.status === 200 && g0.data.saved === false && g0.data.settings.speed === 1)
  const put = await req('/api/me/settings', { method: 'PUT', token: user.token, body: { speed: 1.5, autoNext: false, skip: 15, longPressSpeed: 3, volume: 0.5, pomoFocus: 50, pomoShort: 10, fontScale: 'large', gestureSeek: false, autoBreak: false } })
  check('PUT 云端设置', put.status === 200 && put.data.settings.speed === 1.5 && put.data.settings.skip === 15 && put.data.settings.longPressSpeed === 3)
  const g1 = await req('/api/me/settings', { token: appToken })
  check('云端设置多端同步（APP 会话读到相同设置）', g1.data.saved === true && g1.data.settings.speed === 1.5 && g1.data.settings.pomoFocus === 50 && g1.data.settings.fontScale === 'large' && g1.data.settings.gestureSeek === false)
  const badSet = await req('/api/me/settings', { method: 'PUT', token: user.token, body: { speed: 7, skip: 9999, pomoFocus: 9999 } })
  check('非法设置被夹紧为合法值', badSet.status === 200 && [0.5, 0.75, 1, 1.25, 1.5, 2].includes(badSet.data.settings.speed) && badSet.data.settings.skip === 10 && badSet.data.settings.pomoFocus === 25)
}

console.log('== 个人资料 ==')
{
  const anon = await req('/api/me/profile', { method: 'PUT', body: {} })
  check('未登录更新资料 -> 401', anon.status === 401)
  const ok = await req('/api/me/profile', {
    method: 'PUT', token: user.token,
    body: { nickname: '资料测试员', bio: '每天进步一点点', avatarColor: '#21b6a8', avatarIcon: 'bulb', grade: '高三', learning: ['math'], goals: ['physics'] },
  })
  check('PUT /api/me/profile 更新资料（含学习画像）', ok.status === 200 && ok.data.user.nickname === '资料测试员' && ok.data.user.bio === '每天进步一点点' && ok.data.user.avatarColor === '#21b6a8' && ok.data.user.avatarIcon === 'bulb' && ok.data.user.grade === '高三' && ok.data.user.goals.join() === 'physics')
  const me1 = await req('/api/auth/me', { token: user.token })
  check('更新后 /auth/me 生效', me1.data.user.nickname === '资料测试员' && me1.data.user.avatarIcon === 'bulb' && me1.data.user.grade === '高三')
  const badNick = await req('/api/me/profile', { method: 'PUT', token: user.token, body: { nickname: '', avatarColor: '#21b6a8', avatarIcon: 'bulb' } })
  check('空昵称 -> 400', badNick.status === 400 && badNick.data.code === 'invalid_nickname')
  const longBio = await req('/api/me/profile', { method: 'PUT', token: user.token, body: { nickname: 'x', bio: '长'.repeat(81), avatarColor: '#21b6a8', avatarIcon: 'bulb' } })
  check('签名超长 -> 400', longBio.status === 400 && longBio.data.code === 'invalid_bio')
  const badColor = await req('/api/me/profile', { method: 'PUT', token: user.token, body: { nickname: 'x', avatarColor: 'red', avatarIcon: 'bulb' } })
  check('非法头像颜色 -> 400', badColor.status === 400 && badColor.data.code === 'invalid_avatar_color')
  const badIcon = await req('/api/me/profile', { method: 'PUT', token: user.token, body: { nickname: 'x', avatarColor: '#21b6a8', avatarIcon: 'hacker' } })
  check('非法头像图标 -> 400', badIcon.status === 400 && badIcon.data.code === 'invalid_avatar_icon')
  const badGrade = await req('/api/me/profile', { method: 'PUT', token: user.token, body: { nickname: 'x', avatarColor: '#21b6a8', avatarIcon: 'bulb', grade: '幼儿园' } })
  check('非法年级 -> 400', badGrade.status === 400 && badGrade.data.code === 'invalid_grade')
  const revert = await req('/api/me/profile', { method: 'PUT', token: user.token, body: { nickname: '测试同学', bio: '每天进步一点点', avatarColor: '#5b8cff', avatarIcon: 'user', grade: '高三', learning: ['math', 'physics'], goals: ['english'] } })
  check('恢复昵称（资料保持）', revert.status === 200 && revert.data.user.nickname === '测试同学' && revert.data.user.grade === '高三')
}

console.log('== 收藏夹 ==')
{
  const noAuth = await req('/api/favorites/math-daoshu', { method: 'POST' })
  check('未登录收藏 -> 401', noAuth.status === 401)
  const add = await req('/api/favorites/math-daoshu', { method: 'POST', token: user.token, body: { folder: '冲刺资料' } })
  check('POST 收藏（指定收藏夹）', add.status === 200 && add.data.favorited === true)
  const mv = await req('/api/favorites/math-daoshu', { method: 'PUT', token: user.token, body: { folder: '错题回顾', note: '第二遍刷' } })
  check('PUT 修改收藏夹与备注', mv.status === 200 && mv.data.favorite.folder === '错题回顾' && mv.data.favorite.note === '第二遍刷')
  const detail = await req('/api/topics/math-daoshu', { token: user.token })
  check('详情返回 favorited=true 与收藏数', detail.data.favorited === true && detail.data.favCount >= 1)
  const merge = await req('/api/me/favorites/merge', { method: 'POST', token: user.token, body: { items: [{ topicId: 'physics-lixue', addedAt: '2026-01-01T00:00:00Z' }, { topicId: 'math-daoshu' }, { topicId: 'nope' }] } })
  check('POST 游客收藏合并（去重）', merge.status === 200 && merge.data.added === 1 && merge.data.total === 2)
  const list = await req('/api/me/favorites', { token: user.token })
  check('GET 收藏列表带收藏夹 / 备注 / 进度字段', list.status === 200 && list.data.total === 2 && list.data.items.some((i) => i.folder === '错题回顾' && i.note === '第二遍刷' && 'percent' in i) && list.data.folders.includes('错题回顾'))
  const rm = await req('/api/me/favorites/remove', { method: 'POST', token: user.token, body: { ids: ['physics-lixue'] } })
  check('批量取消收藏', rm.status === 200 && rm.data.removed === 1)
  const nf = await req('/api/favorites/nope', { method: 'POST', token: user.token })
  check('收藏不存在的知识点 -> 404', nf.status === 404)
  const rm2 = await req('/api/favorites/math-daoshu', { method: 'DELETE', token: user.token })
  check('DELETE 收藏', rm2.status === 200 && rm2.data.favorited === false)
}

console.log('== 观看进度 ==')
{
  const save = await req('/api/history', { method: 'POST', token: user.token, body: { topicId: 'math-daoshu', position: 12.5 } })
  check('POST /api/history 保存进度', save.status === 200 && save.data.item.position === 12.5)
  const list = await req('/api/me/history', { token: user.token })
  check('GET /api/me/history', list.status === 200 && list.data.total === 1 && list.data.items[0].topic.id === 'math-daoshu')
  const detail = await req('/api/topics/math-daoshu', { token: user.token })
  check('详情返回 progress', detail.data.progress && detail.data.progress.position === 12.5)
  const nf = await req('/api/history', { method: 'POST', token: user.token, body: { topicId: 'nope', position: 1 } })
  check('保存不存在知识点进度 -> 404', nf.status === 404)
  const clear = await req('/api/me/history', { method: 'DELETE', token: user.token })
  check('清空观看历史', clear.status === 200 && clear.data.removed >= 1)
}

console.log('== 学习笔记 / 要点掌握 ==')
{
  const n0 = await req('/api/topics/math-daoshu', { token: user.token })
  check('未写笔记时 note 为空', n0.data.note === null && n0.data.mastery.length === 0)
  const n1 = await req('/api/topics/math-daoshu/note', { method: 'PUT', token: user.token, body: { content: '  导数单调性：先求导，再讨论符号  ' } })
  check('保存笔记', n1.status === 200 && n1.data.note.content === '导数单调性：先求导，再讨论符号')
  const m1 = await req('/api/topics/math-daoshu/mastery', { method: 'PUT', token: user.token, body: { indices: [2, 0, 0, 999, -1] } })
  check('保存要点掌握（去重排序、忽略非法下标）', m1.status === 200 && m1.data.indices.join() === '0,2')
  const n2 = await req('/api/topics/math-daoshu', { token: appToken })
  check('笔记与掌握多端同步', n2.data.note.content.startsWith('导数单调性') && n2.data.mastery.join() === '0,2')
  const list = await req('/api/me/notes', { token: appToken })
  const hit = list.data.items.find((x) => x.topicId === 'math-daoshu' || (x.topic && x.topic.id === 'math-daoshu'))
  check('我的笔记列表', list.status === 200 && hit && hit.content.startsWith('导数单调性') && hit.mastered === 2 && hit.topic.name)
  const listGuest = await req('/api/me/notes')
  check('未登录不能读笔记列表', listGuest.status === 401)
  const tooLong = await req('/api/topics/math-daoshu/note', { method: 'PUT', token: user.token, body: { content: '长'.repeat(5001) } })
  check('笔记超长 -> 400', tooLong.status === 400)
  const n3 = await req('/api/topics/math-daoshu/note', { method: 'PUT', token: user.token, body: { content: '' } })
  check('清空笔记', n3.status === 200 && n3.data.note === null)
}

console.log('== 番茄钟 / 学习报告 ==')
{
  const p = await req('/api/me/pomodoro', { method: 'POST', token: appToken, body: { minutes: 25, source: 'app' } })
  check('记录一次专注（APP 来源）', p.status === 200 && p.data.session.minutes === 25 && p.data.session.source === 'app' && p.data.todayFocus === 25)
  const p2 = await req('/api/me/pomodoro', { method: 'POST', token: user.token, body: { minutes: 50 } })
  check('记录第二次专注（网页来源）', p2.status === 200 && p2.data.todayFocus === 75 && p2.data.session.source === 'web')
  const bad = await req('/api/me/pomodoro', { method: 'POST', token: user.token, body: { minutes: 0 } })
  check('非法时长 -> 400', bad.status === 400)
  const st = await req('/api/me/stats', { token: user.token })
  check('学习报告：专注统计 / 连续天数 / 活跃日历', st.status === 200 && st.data.todayFocus === 75 && st.data.focusMinutes === 75 && st.data.pomoCount === 2 && st.data.streak >= 1 && st.data.focusDays.length === 30 && st.data.activityDays.length === 14 && st.data.activityDays[13].count > 0)
  const ov = await req('/api/me/overview', { token: user.token })
  check('个人中心聚合返回学习数据', ov.data.user.nickname === '测试同学' && typeof ov.data.stats.streak === 'number' && ov.data.stats.focusMinutes === 75)
}

console.log('== 错题本 ==')
{
  const math = (await req('/api/quizzes?subject=math')).data.quizzes.slice(0, 3)
  const answers = {}
  answers[math[0].id] = 1
  answers[math[1].id] = 2
  answers[math[2].id] = 3
  const wrongIds = []
  for (const q of math) {
    const one = await req('/api/quizzes/grade', { method: 'POST', body: { answers: { [q.id]: answers[q.id] } } })
    if (one.data.details[0].correct === false) wrongIds.push(q.id)
  }
  const g = await req('/api/quizzes/grade', { method: 'POST', token: user.token, body: { answers, subject: 'math' } })
  check('登录判分自动记录成绩与错题', g.status === 200 && g.data.attempt && g.data.attempt.total === 3 && g.data.wrongIds.length === wrongIds.length)
  const wb = await req('/api/me/wrongbook', { token: user.token })
  check('错题本含答错的题（带答案与解析）', wb.status === 200 && wb.data.active === wrongIds.length && wb.data.items.every((i) => typeof i.quiz.answer === 'number' && i.quiz.explain && i.subjectName && !i.mastered) && wb.data.bySubject.math === wrongIds.length)
  const rs = await req('/api/me/wrongbook/resolve', { method: 'POST', token: user.token, body: { ids: wrongIds } })
  check('重练答对 -> 标记已掌握', rs.status === 200 && rs.data.resolved === wrongIds.length)
  const wb2 = await req('/api/me/wrongbook', { token: user.token })
  check('已掌握的题不再计入未掌握', wb2.data.active === 0 && wb2.data.items.every((i) => i.mastered))
  const mg = await req('/api/me/wrongbook/merge', { method: 'POST', token: user.token, body: { counts: { [math[0].id]: 2 } } })
  check('游客错题合并', mg.status === 200 && typeof mg.data.added === 'number')
  const rm = await req('/api/me/wrongbook/remove', { method: 'POST', token: user.token, body: {} })
  check('清空错题本', rm.status === 200)
  const myQ = await req('/api/me/quizzes', { token: user.token })
  check('GET /api/me/quizzes', myQ.status === 200 && myQ.data.attempts.length >= 1)
}

console.log('== 评论 ==')
let cool = 0
{
  const s0 = await req('/api/admin/settings', { token: admin.token })
  cool = s0.data.settings.commentCooldown
  await req('/api/admin/settings', { method: 'PUT', token: admin.token, body: { ...s0.data.settings, commentCooldown: 0 } })
  const noAuth = await req('/api/topics/math-daoshu/comments', { method: 'POST', body: { content: 'hi' } })
  check('未登录评论 -> 401', noAuth.status === 401)
  const add = await req('/api/topics/math-daoshu/comments', { method: 'POST', token: user.token, body: { content: '这道题的切线放缩讲得很清楚' } })
  check('POST 发表评论', add.status === 201 && add.data.comment.nickname === '测试同学' && add.data.comment.userIcon === 'user' && add.data.pending === false)
  const cid = add.data.comment.id
  const reply = await req('/api/topics/math-daoshu/comments', { method: 'POST', token: admin.token, body: { content: '同意，受益了', parentId: cid } })
  check('POST 回复评论（楼中楼）', reply.status === 201 && reply.data.comment.parentId === cid && reply.data.comment.rootId === cid)
  const sub = await req('/api/topics/math-daoshu/comments', { method: 'POST', token: admin.token, body: { content: '再回复一层', parentId: reply.data.comment.id } })
  check('回复的回复仍归属同一楼', sub.status === 201 && sub.data.comment.rootId === cid && sub.data.comment.parentId === reply.data.comment.id)
  const list = await req('/api/topics/math-daoshu/comments?sort=new')
  check('GET 评论列表（含回复预览）', list.status === 200 && list.data.comments.some((c) => c.id === cid && c.replyCount === 2 && c.replies.length === 2))
  const reps = await req('/api/comments/' + cid + '/replies')
  check('GET 全部回复（含「回复 @谁」）', reps.status === 200 && reps.data.total === 2 && reps.data.replies[1].replyTo && reps.data.replies[1].replyTo.id === reply.data.comment.id)
  const like = await req('/api/comments/' + cid + '/like', { method: 'POST', token: admin.token })
  check('POST 点赞评论', like.status === 200 && like.data.liked === true && like.data.likes === 1)
  const unlike = await req('/api/comments/' + cid + '/like', { method: 'POST', token: admin.token })
  check('再次点击取消点赞', unlike.status === 200 && unlike.data.liked === false && unlike.data.likes === 0)
  const edit = await req('/api/comments/' + cid, { method: 'PUT', token: user.token, body: { content: '修改后的评论内容' } })
  check('作者修改评论', edit.status === 200 && edit.data.comment.content === '修改后的评论内容' && edit.data.comment.editedAt)
  const editOther = await req('/api/comments/' + cid, { method: 'PUT', token: admin.token, body: { content: '越权修改' } })
  check('他人修改 -> 拒绝', editOther.status !== 200)
  const empty = await req('/api/topics/math-daoshu/comments', { method: 'POST', token: user.token, body: { content: '   ' } })
  check('空评论 -> 400', empty.status === 400)
  const badParent = await req('/api/topics/physics-lixue/comments', { method: 'POST', token: user.token, body: { content: '跨楼回复', parentId: cid } })
  check('回复其它知识点的评论 -> 拒绝', badParent.status !== 201)
  const rep = await req('/api/comments/' + reply.data.comment.id + '/report', { method: 'POST', token: user.token, body: { reason: '垃圾广告' } })
  check('举报评论', rep.status === 200 && rep.data.ok === true)
  const my = await req('/api/me/comments', { token: user.token })
  check('我的评论列表', my.status === 200 && my.data.items.some((c) => c.id === cid) && my.data.items.find((c) => c.id === cid).topicName === '导数')
  const del = await req('/api/comments/' + cid, { method: 'DELETE', token: user.token })
  check('作者删除评论 -> 有回复则保留占位', del.status === 200)
  const after = await req('/api/topics/math-daoshu/comments?sort=new')
  const tomb = after.data.comments.find((c) => c.id === cid)
  check('已删除评论显示为占位且回复仍在', !!tomb && tomb.status === 'deleted' && tomb.content === '' && tomb.replyCount === 2)
  const likeDel = await req('/api/comments/' + cid + '/like', { method: 'POST', token: admin.token })
  check('已删除评论不能点赞', likeDel.status === 404)
}

console.log('== 站内信 / 反馈 ==')
{
  const ms = await req('/api/me/messages', { token: user.token })
  check('点赞 / 回复产生站内信', ms.status === 200 && ms.data.items.length >= 1 && ms.data.items.some((m) => m.type === 'reply') && ms.data.unread >= 1)
  const un = await req('/api/me/messages/unread', { token: user.token })
  check('未读数接口', un.status === 200 && un.data.unread >= 1)
  const read = await req('/api/me/messages/read', { method: 'POST', token: user.token, body: { all: true } })
  check('全部标记已读', read.status === 200 && read.data.unread === 0)
  const anon = await req('/api/me/messages')
  check('未登录消息中心 -> 401', anon.status === 401)
  const fb = await req('/api/feedback', { method: 'POST', body: { content: '希望增加错题本导出功能', contact: '测试', page: '/tools' } })
  check('游客提交反馈', fb.status === 201 && fb.data.ok === true)
  const short = await req('/api/feedback', { method: 'POST', body: { content: '短' } })
  check('反馈过短 -> 400', short.status === 400)
}

if (admin) {
  const A = admin.token
  console.log('== 管理后台：权限 / 概览 ==')
  {
    const no = await req('/api/admin/dashboard', { token: user.token })
    check('普通用户访问后台 -> 403', no.status === 403 && no.data.code === 'forbidden')
    const anon = await req('/api/admin/dashboard')
    check('未登录访问后台 -> 401', anon.status === 401)
    const d = await req('/api/admin/dashboard?days=7', { token: A })
    check('GET 概览：总量 / 今日 / 趋势 / 分布', d.status === 200 && d.data.totals.users >= 2 && d.data.trend.length === 7 && d.data.totals.focusMinutes >= 75 && Array.isArray(d.data.recentUsers) && Array.isArray(d.data.popularity) && d.data.system.uptimeSeconds >= 0)
  }

  console.log('== 管理后台：用户管理 ==')
  {
    const all = await req('/api/admin/users?size=200', { token: A })
    check('用户列表（含统计与角色）', all.status === 200 && all.data.items.length === all.data.total && all.data.items.some((u) => u.id === admin.id && u.role === 'admin') && all.data.items.find((u) => u.id === user.id).stats.focusMinutes === 75)
    const q = await req('/api/admin/users?q=' + encodeURIComponent('测试同学'), { token: A })
    check('用户搜索（按昵称）', q.status === 200 && q.data.items.some((u) => u.id === user.id))
    const f = await req('/api/admin/users?role=admin', { token: A })
    check('按角色筛选', f.data.items.every((u) => u.role === 'admin') && f.data.items.length >= 1)
    const g = await req('/api/admin/users?grade=' + encodeURIComponent('高三'), { token: A })
    check('按年级筛选', g.data.items.every((u) => u.grade === '高三') && g.data.items.some((u) => u.id === user.id))
    const detail = await req('/api/admin/users/' + user.id, { token: A })
    check('用户详情：会话 / 学习数据 / 活跃日历 / 评论', detail.status === 200 && detail.data.user.id === user.id && detail.data.sessions.length >= 2 && detail.data.sessions.some((x) => x.kind === 'app') && detail.data.activity.length === 30 && detail.data.comments.length >= 1 && detail.data.pomo.length === 2 && detail.data.logins.length >= 1)
    const self = await req('/api/admin/users/' + admin.id + '/ban', { method: 'POST', token: A, body: { banned: true, reason: 'x' } })
    check('不能封禁自己', self.status === 400)
    const note = await req('/api/admin/users/' + user.id + '/note', { method: 'POST', token: A, body: { note: '内部测试号' } })
    check('管理员备注', note.status === 200 && (await req('/api/admin/users/' + user.id, { token: A })).data.user.adminNote === '内部测试号')
    const vip = await req('/api/admin/users/' + user.id + '/vip', { method: 'POST', token: A, body: { days: 30 } })
    check('开通 VIP 30 天', vip.status === 200 && vip.data.user.vipActive === true)
    const revoke = await req('/api/admin/users/' + user.id + '/vip', { method: 'POST', token: A, body: { revoke: true } })
    check('取消 VIP', revoke.status === 200 && revoke.data.user.vipActive === false)
    const prof = await req('/api/admin/users/' + user.id + '/profile', { method: 'POST', token: A, body: { nickname: '管理员改名', bio: '由管理员修改', grade: '高一', avatarColor: '#5b8cff', avatarIcon: 'star', learning: ['math'], goals: [] } })
    check('管理员编辑用户资料', prof.status === 200 && prof.data.user.nickname === '管理员改名' && prof.data.user.avatarIcon === 'star')
    await req('/api/admin/users/' + user.id + '/profile', { method: 'POST', token: A, body: { nickname: '测试同学', bio: '', grade: '高三', avatarColor: '#5b8cff', avatarIcon: 'user', learning: ['math', 'physics'], goals: ['english'] } })
    const logout = await req('/api/admin/users/' + user.id + '/logout', { method: 'POST', token: A })
    const meAfter = await req('/api/auth/me', { token: user.token })
    check('强制下线：全部会话失效', logout.status === 200 && logout.data.count >= 2 && meAfter.data.user === null)
    const relogin = await req('/api/auth/login', { method: 'POST', body: { username: uname, password: '123456' } })
    user.token = relogin.data.token
    const pw = await req('/api/admin/users/' + user.id + '/password', { method: 'POST', token: A, body: { password: 'newpass123' } })
    const oldPw = await req('/api/auth/login', { method: 'POST', body: { username: uname, password: '123456' } })
    const newPw = await req('/api/auth/login', { method: 'POST', body: { username: uname, password: 'newpass123' } })
    check('管理员重置密码（旧密码失效，全部设备下线）', pw.status === 200 && oldPw.status === 401 && newPw.status === 200 && newPw.data.user.role === 'user')
    user.token = newPw.data.token
    const demote = await req('/api/admin/users/' + admin.id + '/role', { method: 'POST', token: A, body: { role: 'user' } })
    check('不能修改自己的角色', demote.status === 400)
    const ban = await req('/api/admin/users/' + user.id + '/ban', { method: 'POST', token: A, body: { banned: true, days: 7, reason: '测试封禁' } })
    const bannedLogin = await req('/api/auth/login', { method: 'POST', body: { username: uname, password: 'newpass123' } })
    const bannedMe = await req('/api/auth/me', { token: user.token })
    check('封禁：无法登录（带原因）且现有会话失效', ban.status === 200 && bannedLogin.status === 403 && bannedLogin.data.code === 'banned' && /测试封禁/.test(bannedLogin.data.error) && bannedLogin.data.permanent === false && bannedMe.data.user === null)
    const bannedList = await req('/api/admin/users?status=banned', { token: A })
    check('按封禁状态筛选', bannedList.data.items.some((u) => u.id === user.id && u.banReason === '测试封禁'))
    const unban = await req('/api/admin/users/' + user.id + '/ban', { method: 'POST', token: A, body: { banned: false } })
    const okLogin = await req('/api/auth/login', { method: 'POST', body: { username: uname, password: 'newpass123' } })
    check('解封后恢复登录', unban.status === 200 && okLogin.status === 200)
    user.token = okLogin.data.token
    const batch = await req('/api/admin/users/batch', { method: 'POST', token: A, body: { ids: [user.id, admin.id], action: 'message', title: '欢迎', content: '批量站内信' } })
    const msg = await req('/api/me/messages', { token: user.token })
    check('批量发送站内信（跳过自己）', batch.status === 200 && batch.data.affected === 1 && msg.data.items.some((m) => m.title === '欢迎'))
    const csvRes = await fetch(BASE + '/api/admin/users/export.csv', { headers: { Authorization: 'Bearer ' + A } })
    const csvBuf = Buffer.from(await csvRes.arrayBuffer())
    const csvText = csvBuf.toString('utf8')
    check('导出用户 CSV（UTF-8 BOM）', csvRes.status === 200 && csvBuf[0] === 0xef && csvBuf[1] === 0xbb && csvBuf[2] === 0xbf && csvText.includes('用户名') && csvText.includes(uname))
    const kick = await req('/api/admin/sessions/000000000000', { method: 'POST', token: A })
    check('下线不存在的会话 -> 404', kick.status === 404)
  }

  console.log('== 管理后台：评论 / 公告 / 消息 / 反馈 / 举报 ==')
  {
    const list = await req('/api/admin/comments?q=' + encodeURIComponent('受益') + '&size=50', { token: A })
    check('后台评论搜索', list.status === 200 && list.data.items.length >= 1 && list.data.items[0].topicName === '导数')
    const target = list.data.items[0]
    const hide = await req('/api/admin/comments/' + target.id + '/status', { method: 'POST', token: A, body: { status: 'hidden' } })
    const pub = await req('/api/topics/math-daoshu/comments?sort=new')
    check('隐藏评论后访客不可见', hide.status === 200 && !pub.data.comments.some((c) => c.id === target.id) && !pub.data.comments.some((c) => (c.replies || []).some((r) => r.id === target.id)))
    const show = await req('/api/admin/comments/' + target.id + '/status', { method: 'POST', token: A, body: { status: 'normal' } })
    check('恢复评论', show.status === 200)
    const add = await req('/api/topics/physics-lixue/comments', { method: 'POST', token: user.token, body: { content: '要置顶的评论' } })
    const pin = await req('/api/admin/comments/' + add.data.comment.id + '/pin', { method: 'POST', token: A, body: { pinned: true } })
    const hot = await req('/api/topics/physics-lixue/comments?sort=hot')
    check('置顶评论排在最前', pin.status === 200 && hot.data.comments[0].id === add.data.comment.id && hot.data.comments[0].pinned === true)
    const del = await req('/api/admin/comments/' + add.data.comment.id, { method: 'DELETE', token: A })
    check('后台彻底删除评论', del.status === 200 && del.data.deleted === 1 && !(await req('/api/topics/physics-lixue/comments')).data.comments.some((c) => c.id === add.data.comment.id))

    const an = await req('/api/admin/announcements', { method: 'POST', token: A, body: { title: '期中冲刺', content: '本周更新导数专题', mode: 'popup', active: true, pinned: true } })
    const site = await req('/api/site')
    check('新建公告并出现在公开设置', an.status === 200 && site.data.announcements.some((a) => a.title === '期中冲刺' && a.mode === 'popup'))
    const aid = an.data.item.id
    const upd = await req('/api/admin/announcements/' + aid, { method: 'PUT', token: A, body: { title: '期中冲刺（更新）', content: '内容已更新', mode: 'bar', active: true } })
    check('编辑公告', upd.status === 200 && (await req('/api/site')).data.announcements.some((a) => a.id === aid && a.title.includes('更新') && a.mode === 'bar'))
    const off = await req('/api/admin/announcements/' + aid, { method: 'PUT', token: A, body: { title: '停用', content: 'x', mode: 'bar', active: false } })
    check('停用公告后不再展示', off.status === 200 && !(await req('/api/site')).data.announcements.some((a) => a.id === aid))
    const delAn = await req('/api/admin/announcements/' + aid, { method: 'DELETE', token: A })
    check('删除公告', delAn.status === 200)

    const broad = await req('/api/admin/messages', { method: 'POST', token: A, body: { broadcast: true, title: '全体通知', content: '今晚维护' } })
    const inbox = await req('/api/me/messages', { token: user.token })
    check('发送全体站内信', broad.status === 200 && inbox.data.items.some((m) => m.title === '全体通知' && m.broadcast))
    const sent = await req('/api/admin/messages', { token: A })
    check('已发送消息列表', sent.status === 200 && sent.data.items.some((m) => m.title === '全体通知'))
    await req('/api/admin/messages', { method: 'POST', token: A, body: { broadcast: true, title: '删除我', content: 'x' } })
    const toDel = (await req('/api/admin/messages', { token: A })).data.items.find((m) => m.title === '删除我')
    check('删除站内信', (await req('/api/admin/messages/' + toDel.id, { method: 'DELETE', token: A })).status === 200)

    const fbs = await req('/api/admin/feedback', { token: A })
    const fb = fbs.data.items.find((f) => f.content.includes('错题本导出'))
    check('反馈列表', fbs.status === 200 && !!fb && fbs.data.counts.pending >= 1)
    const reply = await req('/api/admin/feedback/' + fb.id, { method: 'PUT', token: A, body: { status: 'done', reply: '感谢建议，已排期' } })
    check('处理反馈并回复', reply.status === 200 && reply.data.item.status === 'done' && reply.data.item.reply === '感谢建议，已排期')

    const reps = await req('/api/admin/reports', { token: A })
    const rep = reps.data.items.find((r) => r.reason === '垃圾广告')
    check('举报列表（带被举报评论）', reps.status === 200 && !!rep && !!rep.comment && rep.status === 'pending')
    const act = await req('/api/admin/reports/' + rep.id, { method: 'PUT', token: A, body: { action: 'hide' } })
    check('处理举报：隐藏评论', act.status === 200 && (await req('/api/admin/reports?status=resolved', { token: A })).data.items.some((r) => r.id === rep.id))
    await req('/api/admin/comments/' + rep.comment.id + '/status', { method: 'POST', token: A, body: { status: 'normal' } })
  }

  console.log('== 管理后台：内容管理 ==')
  {
    const sum = await req('/api/admin/content/summary', { token: A })
    check('内容概览', sum.status === 200 && sum.data.topics === 101 && sum.data.quizzes === 30)
    const topics = await req('/api/admin/topics?q=' + encodeURIComponent('导数'), { token: A })
    check('后台知识点列表（含热度）', topics.status === 200 && topics.data.items.some((t) => t.id === 'math-daoshu' && t.inBase && typeof t.views === 'number'))
    const one = await req('/api/admin/topics/math-daoshu', { token: A })
    check('后台知识点详情（含内置原始版本）', one.status === 200 && one.data.topic.id === 'math-daoshu' && !!one.data.base && one.data.base.name === '导数')
    const upd = await req('/api/admin/topics/math-daoshu', {
      method: 'PUT', token: A,
      body: { ...one.data.topic, name: '导数与微分', brief: '后台修改的简介', points: [{ text: '新要点一', t: 30 }, { text: '新要点二' }], hidden: false },
    })
    const pub = await req('/api/topics/math-daoshu')
    check('编辑知识点立即生效（含带时间点的要点）', upd.status === 200 && pub.data.topic.name === '导数与微分' && pub.data.topic.brief === '后台修改的简介' && pub.data.topic.points[0].text === '新要点一' && pub.data.topic.points[0].t === 30 && pub.data.topic.videoSource === 'bilibili')
    const restore = await req('/api/admin/topics/math-daoshu/restore', { method: 'POST', token: A })
    const pub2 = await req('/api/topics/math-daoshu')
    check('恢复内置内容', restore.status === 200 && pub2.data.topic.name === '导数' && pub2.data.topic.points.length === 4 && pub2.data.topic.points.every((p) => !p.t))
    const hideT = await req('/api/admin/topics/math-daoshu', { method: 'PUT', token: A, body: { ...pub2.data.topic, hidden: true } })
    const hiddenPub = await req('/api/topics/math-daoshu')
    const hiddenAdmin = await req('/api/admin/topics/math-daoshu', { token: A })
    const home = await req('/api/home')
    check('隐藏知识点：访客 404、管理员可见、首页不展示', hideT.status === 200 && hiddenPub.status === 404 && hiddenAdmin.status === 200 && home.data.stats.topics === 100)
    await req('/api/admin/topics/math-daoshu/restore', { method: 'POST', token: A })
    check('取消隐藏后恢复', (await req('/api/home')).data.stats.topics === 101)

    const create = await req('/api/admin/topics', { method: 'POST', token: A, body: { subject: 'math', name: '测试知识点', brief: '后台新建', grades: ['grade1', 'grade2'], points: [{ text: '要点 A' }], list: 'topics' } })
    const tid = create.data.topic.id
    const created = await req('/api/topics/' + tid)
    check('新建知识点并加入学科', create.status === 201 && created.status === 200 && created.data.topic.subjectName === '数学知识' && created.data.topic.points.length === 1)
    const subjects = (await req('/api/admin/subjects', { token: A })).data.items
    const mathSub = subjects.find((s) => s.id === 'math')
    check('新知识点出现在学科列表里', mathSub.topics.includes(tid))
    const badBv = await req('/api/admin/topics', { method: 'POST', token: A, body: { subject: 'math', name: '坏 BV', bvid: 'not-a-bv' } })
    check('非法 BV 号 -> 400', badBv.status === 400)
    const move = await req('/api/admin/topics/' + tid, { method: 'PUT', token: A, body: { subject: 'physics', name: '测试知识点', grades: [], points: [] } })
    const moved = await req('/api/topics/' + tid)
    check('知识点跨学科移动', move.status === 200 && moved.data.topic.subjectName === '物理知识')
    const order = await req('/api/admin/topics/order', { method: 'POST', token: A, body: { subject: 'math', topics: ['math-daoshu', 'math-jihe'], extra: [] } })
    const mathView = await req('/api/subjects/math')
    check('调整知识点顺序', order.status === 200 && mathView.data.subject.topics[0].id === 'math-daoshu' && mathView.data.subject.topics[1].id === 'math-jihe')
    const subRestore = await req('/api/admin/subjects/math/restore', { method: 'POST', token: A })
    check('恢复学科原始顺序', subRestore.status === 200 && (await req('/api/subjects/math')).data.subject.topics[0].id === 'math-jihe')
    const delT = await req('/api/admin/topics/' + tid, { method: 'DELETE', token: A })
    check('删除知识点（连同关联数据）', delT.status === 200 && (await req('/api/topics/' + tid)).status === 404)

    const q = await req('/api/admin/quizzes', { method: 'POST', token: A, body: { subject: 'math', topic: 'math-daoshu', stem: '测试题干', options: ['A', 'B'], answer: 1, explain: '解析' } })
    const qid = q.data.quiz.id
    const qPub = await req('/api/quizzes')
    check('新建题目', q.status === 201 && qPub.data.quizzes.some((x) => x.id === qid) && qPub.data.total === 31)
    const badQ = await req('/api/admin/quizzes', { method: 'POST', token: A, body: { subject: 'math', stem: 'x', options: ['A'], answer: 0 } })
    check('选项不足 -> 400', badQ.status === 400)
    const qUpd = await req('/api/admin/quizzes/' + qid, { method: 'PUT', token: A, body: { subject: 'math', topic: 'math-daoshu', stem: '改后的题干', options: ['甲', '乙', '丙'], answer: 2, explain: '新解析' } })
    check('编辑题目', qUpd.status === 200 && qUpd.data.quiz.options.length === 3)
    await req('/api/admin/quizzes/' + qid, { method: 'DELETE', token: A })
    check('删除题目', (await req('/api/quizzes')).data.total === 30)

    const f = await req('/api/admin/formulas', { method: 'POST', token: A, body: { category: '物理', name: '测试公式', expr: 'E = mc^2', note: '' } })
    check('新建公式', f.status === 201 && (await req('/api/formulas')).data.formulas.some((x) => x.id === f.data.formula.id))
    const fUpd = await req('/api/admin/formulas/' + f.data.formula.id, { method: 'PUT', token: A, body: { category: '物理', name: '测试公式2', expr: 'p = mv' } })
    check('编辑公式', fUpd.status === 200 && fUpd.data.formula.name === '测试公式2')
    await req('/api/admin/formulas/' + f.data.formula.id, { method: 'DELETE', token: A })
    check('删除公式', (await req('/api/formulas')).data.formulas.length === 20)

    const doc = await req('/api/admin/library', { method: 'POST', token: A, body: { title: '测试资料', subject: 'math', desc: '后台新建', vip: false, content: '# 测试资料\n正文' } })
    const did = doc.data.doc.id
    const docPub = await req('/api/library/' + did)
    check('新建资料（Markdown 正文）', doc.status === 201 && docPub.status === 200 && docPub.data.content.includes('测试资料'))
    const libList = await req('/api/admin/library', { token: A })
    check('后台资料列表带正文', libList.data.items.find((x) => x.doc.id === did).content.includes('正文'))
    const dUpd = await req('/api/admin/library/' + did, { method: 'PUT', token: A, body: { title: '测试资料（改）', subject: 'math', desc: 'x', vip: true, content: '改后正文' } })
    const docPub2 = await req('/api/library/' + did)
    check('编辑资料（改 VIP 后锁定）', dUpd.status === 200 && docPub2.data.locked === true && docPub2.data.doc.vip === true)
    await req('/api/admin/library/' + did, { method: 'DELETE', token: A })
    check('删除资料', (await req('/api/library')).data.docs.length === 6)

    const ads = await req('/api/admin/ads', { token: A })
    const ad = ads.data.items[0].ad
    const adUpd = await req('/api/admin/ads/' + ad.id, { method: 'PUT', token: A, body: { title: '后台改的专题', subtitle: ad.subtitle, link: ad.link, subject: ad.subject, side: ad.side, hidden: true } })
    const homeAds = (await req('/api/home')).data.ads
    check('编辑并隐藏广告位', adUpd.status === 200 && !homeAds.some((x) => x.id === ad.id) && homeAds.length === 3)
    await req('/api/admin/ads/' + ad.id, { method: 'PUT', token: A, body: { title: ad.title, subtitle: ad.subtitle, link: ad.link, subject: ad.subject, side: ad.side, hidden: false } })
    check('恢复广告位', (await req('/api/home')).data.ads.length === 4)

    const sub = await req('/api/admin/subjects', { method: 'POST', token: A, body: { name: '测试学科', color: ['#123456'], intro: 'x' } })
    const sid = sub.data.subject.id
    check('新建学科', sub.status === 201 && (await req('/api/subjects')).data.subjects.some((x) => x.id === sid))
    const subUpd = await req('/api/admin/subjects/' + sid, { method: 'PUT', token: A, body: { name: '测试学科2', color: ['#123456'], intro: 'y', topics: [], extra: [], hidden: false } })
    check('编辑学科', subUpd.status === 200 && subUpd.data.subject.name === '测试学科2')
    const subDel = await req('/api/admin/subjects/' + sid, { method: 'DELETE', token: A })
    check('删除空学科', subDel.status === 200 && (await req('/api/subjects')).data.subjects.length === 10)
    const delNonEmpty = await req('/api/admin/subjects/math', { method: 'DELETE', token: A })
    check('删除非空学科 -> 400', delNonEmpty.status === 400 && delNonEmpty.data.code === 'not_empty')
  }

  console.log('== 管理后台：站点设置 / 日志 / 备份 / 维护模式 ==')
  {
    const g = await req('/api/admin/settings', { token: A })
    const orig = g.data.settings
    check('GET 站点设置（含敏感词等完整字段）', g.status === 200 && Array.isArray(orig.sensitiveWords) && Array.isArray(orig.announcements))
    const put = await req('/api/admin/settings', { method: 'PUT', token: A, body: { ...orig, siteName: '测试站名', slogan: '新口号', hotSearches: ['测试热词'], sensitiveWords: ['笨蛋'], vipFreeEnabled: false } })
    const site = await req('/api/site')
    check('保存站点设置并生效', put.status === 200 && site.data.site.name === '测试站名' && site.data.site.slogan === '新口号' && site.data.hotSearches[0] === '测试热词' && site.data.vipFreeEnabled === false)
    const sens = await req('/api/topics/math-jihe/comments', { method: 'POST', token: user.token, body: { content: '你是笨蛋' } })
    check('敏感词拦截评论', sens.status === 400 && sens.data.code === 'sensitive')
    const vipOff = await req('/api/me/vip/free', { method: 'POST', token: user.token })
    check('关闭 VIP 领取后 -> 403', vipOff.status === 403 && vipOff.data.code === 'vip_disabled')
    const reviewText = '待审核的评论 ' + rand
    const review = await req('/api/admin/settings', { method: 'PUT', token: A, body: { ...orig, commentReview: true, hotSearches: ['导数'] } })
    const pending = await req('/api/topics/math-jihe/comments', { method: 'POST', token: user.token, body: { content: reviewText } })
    const pubList = await req('/api/topics/math-jihe/comments')
    const ownList = await req('/api/topics/math-jihe/comments', { token: user.token })
    const admList = await req('/api/topics/math-jihe/comments', { token: A })
    check('先审后发：仅作者与管理员可见', review.status === 200 && pending.status === 201 && pending.data.pending === true && !pubList.data.comments.some((c) => c.content === reviewText) && ownList.data.comments.some((c) => c.content === reviewText && c.status === 'pending') && admList.data.comments.some((c) => c.content === reviewText && c.status === 'pending'))
    const approve = await req('/api/admin/comments?status=pending', { token: A })
    const pend = approve.data.items.find((c) => c.content === reviewText)
    await req('/api/admin/comments/' + pend.id + '/status', { method: 'POST', token: A, body: { status: 'normal' } })
    check('审核通过后公开可见', (await req('/api/topics/math-jihe/comments')).data.comments.some((c) => c.content === reviewText))
    const coolSet = await req('/api/admin/settings', { method: 'PUT', token: A, body: { ...orig, commentCooldown: 60 } })
    await req('/api/topics/math-jihe/comments', { method: 'POST', token: user.token, body: { content: '第一条' } })
    const fast = await req('/api/topics/math-jihe/comments', { method: 'POST', token: user.token, body: { content: '第二条' } })
    check('发言冷却 -> 429', coolSet.status === 200 && fast.status === 429 && fast.data.code === 'cooldown')
    const back = await req('/api/admin/settings', { method: 'PUT', token: A, body: { ...orig, commentCooldown: cool } })
    check('恢复站点设置', back.status === 200 && (await req('/api/site')).data.site.name === orig.siteName)

    // 免费领取 VIP（不再有卡密）：未登录 401、登录后一键永久、管理员可撤销
    const vipAnon = await req('/api/me/vip/free', { method: 'POST' })
    check('未登录领取 VIP -> 401', vipAnon.status === 401)
    const claim = await req('/api/me/vip/free', { method: 'POST', token: user.token })
    check('一键免费领取永久 VIP', claim.status === 200 && claim.data.user.vipActive === true && claim.data.user.vipExpire)
    const revokeBack = await req('/api/admin/users/' + user.id + '/vip', { method: 'POST', token: A, body: { revoke: true } })
    check('管理员撤销 VIP 后恢复普通用户', revokeBack.status === 200 && revokeBack.data.user.vipActive === false)

    const logs = await req('/api/admin/logs?kind=audit&size=100', { token: A })
    check('操作日志', logs.status === 200 && logs.data.items.some((x) => x.action === 'site_settings') && logs.data.items.some((x) => x.action === 'ban') && logs.data.admins[admin.id])
    const loginLogs = await req('/api/admin/logs?kind=login', { token: A })
    check('登录日志（含失败记录）', loginLogs.status === 200 && loginLogs.data.items.some((x) => !x.success))
    const backup = await req('/api/admin/backup', { token: A, raw: true })
    const backupData = typeof backup.data === 'string' ? JSON.parse(backup.data) : backup.data
    check('数据备份下载', backup.status === 200 && !!backupData.users && !!backupData.settings)
    const reset = await req('/api/admin/reset-stats', { method: 'POST', token: A, body: { confirm: 'no' } })
    check('清空统计需二次确认', reset.status === 400)

    const maint = await req('/api/admin/settings', { method: 'PUT', token: A, body: { ...orig, maintenance: true, maintenanceNotice: '系统升级中' } })
    const userCall = await req('/api/me/overview', { token: user.token })
    const anonCall = await req('/api/home')
    const adminCall = await req('/api/admin/dashboard', { token: A })
    const siteInfo = await req('/api/site')
    check('维护模式：普通用户 503、管理员不受影响、/api/site 可读', maint.status === 200 && userCall.status === 503 && userCall.data.code === 'maintenance' && anonCall.status === 503 && adminCall.status === 200 && siteInfo.status === 200 && siteInfo.data.maintenance === true && siteInfo.data.maintenanceNotice === '系统升级中')
    await req('/api/admin/settings', { method: 'PUT', token: A, body: orig })
    check('关闭维护模式', (await req('/api/home')).status === 200)

    const closed = await req('/api/admin/settings', { method: 'PUT', token: A, body: { ...orig, registrationOpen: false, registerNotice: '暂不开放注册' } })
    const reg = await req('/api/auth/register', { method: 'POST', body: { username: 'zz_' + rand, password: '123456' } })
    check('关闭注册 -> 403 并返回提示', closed.status === 200 && reg.status === 403 && reg.data.code === 'registration_closed' && reg.data.error === '暂不开放注册')
    await req('/api/admin/settings', { method: 'PUT', token: A, body: orig })
  }

  console.log('== 数据导出 / 注销 ==')
  {
    const ex = await req('/api/me/export', { token: user.token, raw: true })
    const data = typeof ex.data === 'string' ? JSON.parse(ex.data) : ex.data
    check('导出我的数据（JSON）', ex.status === 200 && data.profile.username === uname && data.pomodoro.length === 2 && data.quizAttempts.length >= 1 && !!data.settings)
    const bad = await req('/api/me/account', { method: 'DELETE', token: user.token, body: { password: 'wrong' } })
    check('注销需校验密码', bad.status === 400)
    const del = await req('/api/me/account', { method: 'DELETE', token: user.token, body: { password: 'newpass123' } })
    const gone = await req('/api/auth/me', { token: user.token })
    check('注销账号后会话失效', del.status === 200 && gone.data.user === null)
    const adminDel = await req('/api/admin/users/' + admin.id, { method: 'DELETE', token: A })
    check('管理员账号不可被删除', adminDel.status === 400)
  }
} else {
  console.log('  (跳过管理后台测试：没有可用管理员账号)')
}

console.log(`\n${pass} passed, ${fail} failed`)
if (failures.length) console.log('失败项：\n  ' + failures.join('\n  '))
process.exit(fail ? 1 : 0)
