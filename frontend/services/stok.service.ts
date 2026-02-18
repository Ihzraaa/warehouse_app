import api from './api'
import { ApiResponse, StokWithBarang, Stok, HistoryStokWithBarang, HistoryStok } from '@/types'

export const stokService = {
  getAll: async (page = 1, limit = 10): Promise<ApiResponse<StokWithBarang[]>> => {
    const response = await api.get('/stok', {
      params: { page, limit },
    })
    return response.data
  },

  getByBarangId: async (barangId: number): Promise<ApiResponse<Stok>> => {
    const response = await api.get(`/stok/${barangId}`)
    return response.data
  },

  getHistory: async (page = 1, limit = 10): Promise<ApiResponse<HistoryStokWithBarang[]>> => {
    const response = await api.get('/history-stok', {
      params: { page, limit },
    })
    return response.data
  },

  getHistoryByBarangId: async (barangId: number, page = 1, limit = 10): Promise<ApiResponse<HistoryStok[]>> => {
    const response = await api.get(`/history-stok/${barangId}`, {
      params: { page, limit },
    })
    return response.data
  },
}
