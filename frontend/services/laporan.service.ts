import api from './api'

export interface LaporanStokParams {
  page?: number
  limit?: number
}

export interface LaporanTransaksiParams {
  page?: number
  limit?: number
  start_date?: string
  end_date?: string
}

export const laporanService = {
  // Get laporan stok akhir
  getLaporanStok: async (params: LaporanStokParams = {}) => {
    const { page = 1, limit = 10 } = params
    const response = await api.get('/laporan/stok', {
      params: { page, limit },
    })
    return response.data
  },

  // Get laporan penjualan
  getLaporanPenjualan: async (params: LaporanTransaksiParams = {}) => {
    const { page = 1, limit = 10, start_date, end_date } = params
    const response = await api.get('/laporan/penjualan', {
      params: { page, limit, start_date, end_date },
    })
    return response.data
  },

  // Get laporan pembelian
  getLaporanPembelian: async (params: LaporanTransaksiParams = {}) => {
    const { page = 1, limit = 10, start_date, end_date } = params
    const response = await api.get('/laporan/pembelian', {
      params: { page, limit, start_date, end_date },
    })
    return response.data
  },
}
