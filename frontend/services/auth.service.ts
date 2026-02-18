import api from './api'
import { LoginRequest, LoginResponse } from '@/types'

export const authService = {
  login: async (data: LoginRequest): Promise<LoginResponse> => {
    const response = await api.post('/login', data)
    return response.data
  },

  logout: () => {
    localStorage.removeItem('token')
    localStorage.removeItem('role')
    localStorage.removeItem('username')
    window.location.href = '/login'
  },

  isAuthenticated: (): boolean => {
    return !!localStorage.getItem('token')
  },
}
