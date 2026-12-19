import { getToken } from './api'
import { state, toast } from './store'

export async function downloadDoc(doc, router) {
  if (doc.locked) {
    toast('该资料为 VIP 专享，请先开通 VIP')
    if (router) router.push('/vip')
    return false
  }
  // APP 内嵌 WebView：blob 下载不可用，直接走下载链接交给 Android DownloadManager 处理
  if (state.isApp) {
    const a = document.createElement('a')
    a.href = `/api/library/${doc.id}/download`
    document.body.appendChild(a)
    a.click()
    a.remove()
    toast('已开始下载', 'ok')
    return true
  }
  try {
    const headers = {}
    const token = getToken()
    if (token) headers.Authorization = 'Bearer ' + token
    const res = await fetch(`/api/library/${doc.id}/download`, { headers, credentials: 'include' })
    if (!res.ok) {
      let msg = '下载失败，请稍后重试'
      try {
        const data = await res.json()
        if (data && data.error) msg = data.error
      } catch {
        /* ignore */
      }
      toast(msg, 'error')
      if (res.status === 403 && router) router.push('/vip')
      return false
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${doc.title}.md`
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(url), 1500)
    toast('已开始下载', 'ok')
    return true
  } catch {
    toast('网络错误，下载失败', 'error')
    return false
  }
}
