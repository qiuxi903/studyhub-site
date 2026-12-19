const TOKEN_KEY = 'sh_token'

export function getToken() {
  try {
    return localStorage.getItem(TOKEN_KEY) || ''
  } catch {
    return ''
  }
}

export function setToken(token) {
  try {
    if (token) localStorage.setItem(TOKEN_KEY, token)
    else localStorage.removeItem(TOKEN_KEY)
  } catch {
    /* ignore */
  }
}

// 全局错误回调（由 store 注册）：维护模式、登录态失效等需要整站响应的情况。
let errorHandler = null
export function setApiErrorHandler(fn) {
  errorHandler = fn
}

export async function api(path, opts = {}) {
  const headers = { ...(opts.headers || {}) }
  const hasBody = opts.body !== undefined
  if (hasBody && !(opts.body instanceof FormData)) headers['Content-Type'] = 'application/json'
  const token = getToken()
  if (token) headers.Authorization = 'Bearer ' + token

  let res
  try {
    res = await fetch('/api' + path, {
      method: opts.method || 'GET',
      headers,
      body: hasBody ? JSON.stringify(opts.body) : undefined,
      credentials: 'include',
    })
  } catch {
    const err = new Error('网络连接失败，请检查网络后重试')
    err.code = 'network'
    throw err
  }

  const ct = res.headers.get('content-type') || ''
  let data = null
  if (ct.includes('application/json')) {
    data = await res.json().catch(() => null)
  }
  if (!res.ok) {
    const err = new Error((data && data.error) || `请求失败 (${res.status})`)
    err.status = res.status
    err.code = data && data.code
    err.data = data
    if (errorHandler) errorHandler(err)
    throw err
  }
  return data
}
