import { ref, computed } from 'vue'
import { setAuthToken, clearAuthToken, api } from '@/utils/api'
import { extractUidFromToken } from '@/utils/jwt'
import { setItem, getItem, removeItem } from '@/utils/storage'
import type { AuthStored } from '@/types/auth'

const STORAGE_KEY = 'combat-im.auth'

const token = ref('')
const uid = ref('')
const username = ref('')
const avatar = ref('')
const isAuthenticated = computed(() => !!token.value)

export function useAuth() {
  async function login(user: string, password: string): Promise<boolean> {
    const res = await api('/api/v1/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: user, password }),
    })
    if (!res.ok) return false
    const json = await res.json()
    const data = json.data
    token.value = data.token
    const tokenUid = extractUidFromToken(data.token)
    uid.value = tokenUid || (data.uid != null ? String(data.uid) : '')
    username.value = data.username
    avatar.value = data.avatar || ''
    setAuthToken(token.value)
    persist()
    return true
  }

  async function register(user: string, password: string, av: string): Promise<boolean> {
    const res = await api('/api/v1/auth/register', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: user, password, avatar: av }),
    })
    return res.ok
  }

  function logout() {
    token.value = ''
    uid.value = ''
    username.value = ''
    avatar.value = ''
    clearAuthToken()
    removeItem(STORAGE_KEY)
  }

  function persist() {
    setItem<AuthStored>(STORAGE_KEY, {
      token: token.value,
      uid: uid.value,
      username: username.value,
      avatar: avatar.value,
    })
  }

  function init(): boolean {
    const stored = getItem<AuthStored | null>(STORAGE_KEY, null)
    if (!stored || !stored.token) return false
    const tokenUid = extractUidFromToken(stored.token)
    token.value = stored.token
    uid.value = tokenUid || (stored.uid != null ? String(stored.uid) : '')
    username.value = stored.username
    avatar.value = stored.avatar || ''
    setAuthToken(token.value)
    return true
  }

  return { token, uid, username, avatar, isAuthenticated, login, register, logout, init }
}
