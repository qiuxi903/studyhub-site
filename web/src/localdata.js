// 游客（未登录）在本机保存的学习数据：收藏 / 错题 / 笔记 / 要点掌握。
// 登录后由 store.mergeLocalToCloud() 一次性并入云端并清空本机副本。
// 本机数据不是响应式的：写入时递增 localVersion.n，页面里的 computed 读取它即可自动刷新。
import { reactive } from 'vue'

export const localVersion = reactive({ n: 0 })

const FAV = 'sh_local_fav_v1'
const WRONG = 'sh_local_wrong_v1'
const NOTE = 'sh_local_notes_v1'
const MASTERY = 'sh_local_mastery_v1'

function read(key, fallback) {
  try {
    const v = JSON.parse(localStorage.getItem(key) || 'null')
    return v ?? fallback
  } catch {
    return fallback
  }
}

function write(key, value) {
  try {
    if (value === null || value === undefined) localStorage.removeItem(key)
    else localStorage.setItem(key, JSON.stringify(value))
  } catch {
    /* ignore */
  }
  localVersion.n++
}

export const localFav = {
  list: () => read(FAV, []),
  has(id) {
    return this.list().some((f) => f.topicId === id)
  },
  // 返回切换后的状态
  toggle(id) {
    const list = this.list()
    const idx = list.findIndex((f) => f.topicId === id)
    if (idx >= 0) {
      list.splice(idx, 1)
      write(FAV, list)
      return false
    }
    list.unshift({ topicId: id, addedAt: new Date().toISOString() })
    write(FAV, list.slice(0, 300))
    return true
  },
  remove(id) {
    write(FAV, this.list().filter((f) => f.topicId !== id))
  },
  clear: () => write(FAV, null),
}

export const localWrong = {
  counts: () => read(WRONG, {}),
  add(ids) {
    const c = this.counts()
    for (const id of ids || []) c[id] = (c[id] || 0) + 1
    write(WRONG, c)
  },
  // ids 为空 = 清空
  remove(ids) {
    if (!ids || !ids.length) return write(WRONG, null)
    const c = this.counts()
    for (const id of ids) delete c[id]
    write(WRONG, c)
  },
  clear: () => write(WRONG, null),
}

export const localNote = {
  get(id) {
    return read(NOTE, {})[id] || null
  },
  set(id, content) {
    const all = read(NOTE, {})
    if (content) all[id] = { content, updatedAt: new Date().toISOString() }
    else delete all[id]
    write(NOTE, all)
  },
  all: () => read(NOTE, {}),
  clear: () => write(NOTE, null),
}

export const localMastery = {
  get(id) {
    return read(MASTERY, {})[id] || []
  },
  set(id, indices) {
    const all = read(MASTERY, {})
    if (indices && indices.length) all[id] = indices
    else delete all[id]
    write(MASTERY, all)
  },
  all: () => read(MASTERY, {}),
  clear: () => write(MASTERY, null),
}

// clearLocalStudyData 「设置 → 数据」里的一键清理本机数据
export function clearLocalStudyData() {
  ;[FAV, WRONG, NOTE, MASTERY, 'sh_video_progress_v1'].forEach((k) => write(k, null))
}
