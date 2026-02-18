import api from './api'
import { ApiResponse, BeliHeader, PembelianWithDetails, CreatePembelianRequest } from '@/types'

export const pembelianService = {
  create: async (data: CreatePembelianRequest): Promise<ApiResponse<any>> => {
    const response = await api.post('/pembelian', data)
    return response.data
  },

  getAll: async (page = 1, limit = 10, startDate?: string, endDate?: string): Promise<ApiResponse<BeliHeader[]>> => {
    const params: any = { page, limit }
    if (startDate) params.start_date = startDate
    if (endDate) params.end_date = endDate
    
    const response = await api.get('/pembelian', { params })
    return response.data
  },

  getById: async (id: number): Promise<ApiResponse<PembelianWithDetails>> => {
    const response = await api.get(`/pembelian/${id}`)
    return response.data
  },

  update: async (id: number, data: { no_faktur: string; supplier: string }): Promise<ApiResponse<any>> => {
    const response = await api.put(`/pembelian/${id}`, data)
    return response.data
  },

  delete: async (id: number): Promise<ApiResponse<any>> => {
    const response = await api.delete(`/pembelian/${id}`)
    return response.data
  },
}
