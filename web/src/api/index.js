import axios from 'axios'

const TOKEN_KEY = 'pms_token'
const USER_KEY = 'pms_user'

const http = axios.create({
  baseURL: '/pms/api/v1',
  timeout: 15000
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers.Authorization = 'Bearer ' + token
  }
  return config
})

http.interceptors.response.use(
  (resp) => resp.data,
  (err) => {
    const status = err && err.response && err.response.status
    if (status === 401) {
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
      if (window.location.pathname !== '/pms/login') {
        window.location.assign('/pms/login')
      }
    }
    return Promise.reject(err)
  }
)

export function msg(err) {
  const data = err && err.response && err.response.data
  return (data && (data.error || data.message)) || (err && err.message) || '请求失败'
}

export const api = {
  health: () => http.get('/health'),
  authStatus: () => http.get('/auth/status'),
  login: (username, password) => http.post('/auth/login', { username, password }),
  logout: () => http.post('/auth/logout'),
  me: () => http.get('/auth/me'),
  dashboard: () => http.get('/dashboard'),
  fields: () => http.get('/fields'),
  projects: {
    list: (params) => http.get('/projects', { params: params || {} }),
    get: (id) => http.get('/projects/' + id),
    create: (data) => http.post('/projects', data),
    update: (id, data) => http.put('/projects/' + id, data),
    remove: (id) => http.delete('/projects/' + id)
  }
}

export { http, TOKEN_KEY, USER_KEY }
