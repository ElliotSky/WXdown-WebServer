import { create } from 'zustand'
import { User } from '../types'

interface AuthState {
  token: string | null
  refreshToken: string | null
  user: User | null
  isAuthenticated: boolean
  setAuth: (token: string, refreshToken: string, user: User) => void
  clearAuth: () => void
  updateUser: (user: User) => void
}

export const useAuthStore = create<AuthState>()((set) => {
  // 从localStorage初始化
  const token = localStorage.getItem('token')
  const refreshToken = localStorage.getItem('refresh_token')
  const userStr = localStorage.getItem('user')
  let user: User | null = null
  if (userStr) {
    try {
      user = JSON.parse(userStr)
    } catch (e) {
      // ignore
    }
  }

  return {
    token,
    refreshToken,
    user,
    isAuthenticated: !!token,
    setAuth: (token, refreshToken, user) => {
      localStorage.setItem('token', token)
      localStorage.setItem('refresh_token', refreshToken)
      localStorage.setItem('user', JSON.stringify(user))
      set({ token, refreshToken, user, isAuthenticated: true })
    },
    clearAuth: () => {
      localStorage.removeItem('token')
      localStorage.removeItem('refresh_token')
      localStorage.removeItem('user')
      set({ token: null, refreshToken: null, user: null, isAuthenticated: false })
    },
    updateUser: (user) => {
      localStorage.setItem('user', JSON.stringify(user))
      set({ user })
    },
  }
})

