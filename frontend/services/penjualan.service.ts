import api from './api'
import { ApiResponse, JualHeader, PenjualanWithDetails, CreatePenjualanRequest } from '@/types'

export const penjualanService = {
  create: async (data: CreatePenjualanRequest): Promise<ApiResponse<any>> => {
    const response = await api.post('/penjualan', data)
    return response.data
  },

  getAll: async (page = 1, limit = 10, startDate?: string, endDate?: string): Promise<ApiResponse<JualHeader[]>> => {
    const params: any = { page, limit }
    if (startDate) params.start_date = startDate
    if (endDate) params.end_date = endDate
    
    const response = await api.get('/penjualan', { params })
    return response.data
  },

  getById: async (id: number): Promise<ApiResponse<PenjualanWithDetails>> => {
    const response = await api.get(`/penjualan/${id}`)
    return response.data
  },

  update: async (id: number, data: { no_faktur: string; customer: string }): Promise<ApiResponse<any>> => {
    const response = await api.put(`/penjualan/${id}`, data)
    return response.data
  },

  delete: async (id: number): Promise<ApiResponse<any>> => {
    const response = await api.delete(`/penjualan/${id}`)
    return response.data
  },
}
