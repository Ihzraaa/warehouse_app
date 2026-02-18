import api from './api'
import { ApiResponse, Barang, BarangWithStok, CreateBarangRequest } from '@/types'

export const barangService = {
  getAll: async (search?: string, page = 1, limit = 10): Promise<ApiResponse<Barang[]>> => {
    const response = await api.get('/barang', {
      params: { search, page, limit },
    })
    return response.data
  },

  getById: async (id: number): Promise<ApiResponse<Barang>> => {
    const response = await api.get(`/barang/${id}`)
    return response.data
  },

  create: async (data: CreateBarangRequest): Promise<ApiResponse<any>> => {
    const response = await api.post('/barang', data)
    return response.data
  },

  update: async (id: number, data: CreateBarangRequest): Promise<ApiResponse<any>> => {
    const response = await api.put(`/barang/${id}`, data)
    return response.data
  },

  delete: async (id: number): Promise<ApiResponse<any>> => {
    const response = await api.delete(`/barang/${id}`)
    return response.data
  },

  getWithStok: async (search?: string, page = 1, limit = 10): Promise<ApiResponse<BarangWithStok[]>> => {
    const response = await api.get('/barang/stok', {
      params: { search, page, limit },
    })
    return response.data
  },
}
