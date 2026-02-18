export interface User {
  id: number
  username: string
  full_name: string
  role: string
  created_at: string
}

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  success: boolean
  token: string
  message: string
  role: string
  username: string
}

export interface Barang {
  id: number
  kode_barang: string
  nama_barang: string
  harga_beli: number
  harga_jual: number
  satuan: string
  deskripsi: string
  created_at: string
  updated_at: string
}

export interface BarangWithStok extends Barang {
  stok_akhir: number
}

export interface CreateBarangRequest {
  kode_barang: string
  nama_barang: string
  harga_beli: number
  harga_jual: number
  satuan: string
  deskripsi: string
}

export interface Stok {
  id: number
  barang_id: number
  stok_akhir: number
  updated_at: string
}

export interface StokWithBarang {
  barang_id: number
  kode_barang: string
  nama_barang: string
  satuan: string
  stok_akhir: number
  harga_beli: number
  harga_jual: number
  updated_at: string
}

export interface HistoryStok {
  id: number
  barang_id: number
  jenis_transaksi: string
  jumlah: number
  stok_sebelum: number
  stok_sesudah: number
  keterangan: string
  created_at: string
}

export interface HistoryStokWithBarang extends HistoryStok {
  kode_barang: string
  nama_barang: string
}

export interface BeliHeader {
  id: number
  no_faktur: string
  supplier: string
  total: number
  user_id: number
  status: string
  created_at: string
  items?: string
  total_qty?: number
}

export interface BeliDetail {
  id: number
  beli_header_id: number
  barang_id: number
  qty: number
  harga: number
  subtotal: number
}

export interface BeliDetailWithBarang extends BeliDetail {
  kode_barang: string
  nama_barang: string
  satuan: string
}

export interface PembelianWithDetails {
  id: number
  no_faktur: string
  supplier: string
  total: number
  user_id: number
  status: string
  created_at: string
  details: BeliDetailWithBarang[]
}

export interface CreatePembelianRequest {
  no_faktur: string
  supplier: string
  details: {
    barang_id: number
    qty: number
    harga: number
  }[]
}

export interface JualHeader {
  id: number
  no_faktur: string
  customer: string
  total: number
  user_id: number
  status: string
  created_at: string
  items?: string
  total_qty?: number
}

export interface JualDetail {
  id: number
  jual_header_id: number
  barang_id: number
  qty: number
  harga: number
  subtotal: number
}

export interface JualDetailWithBarang extends JualDetail {
  kode_barang: string
  nama_barang: string
  satuan: string
}

export interface PenjualanWithDetails {
  id: number
  no_faktur: string
  customer: string
  total: number
  user_id: number
  status: string
  created_at: string
  details: JualDetailWithBarang[]
}

export interface CreatePenjualanRequest {
  no_faktur: string
  customer: string
  details: {
    barang_id: number
    qty: number
    harga: number
  }[]
}

export interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
  meta?: {
    page: number
    limit: number
    total: number
  }
}
