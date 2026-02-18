'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import { toast } from 'react-toastify'
import Sidebar from '@/components/Sidebar'
import Table from '@/components/Table'
import Pagination from '@/components/Pagination'
import Button from '@/components/Button'
import Input from '@/components/Input'
import { penjualanService } from '@/services/penjualan.service'
import { barangService } from '@/services/barang.service'
import { JualHeader, BarangWithStok, CreatePenjualanRequest } from '@/types'

export default function PenjualanPage() {
  const router = useRouter()
  const [penjualans, setPenjualans] = useState<JualHeader[]>([])
  const [page, setPage] = useState(1)
  const [totalPages, setTotalPages] = useState(1)
  const [loading, setLoading] = useState(true)
  const [showModal, setShowModal] = useState(false)
  const [showDetailModal, setShowDetailModal] = useState(false)
  const [selectedDetail, setSelectedDetail] = useState<any>(null)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [barangs, setBarangs] = useState<BarangWithStok[]>([])
  const [startDate, setStartDate] = useState('')
  const [endDate, setEndDate] = useState('')
  const [userRole, setUserRole] = useState<string>('')
  const [formData, setFormData] = useState({
    no_faktur: '',
    customer: '',
  })
  const [details, setDetails] = useState<Array<{
    barang_id: number
    qty: number
    harga: number
  }>>([{ barang_id: 0, qty: 0, harga: 0 }])

  useEffect(() => {
    const token = localStorage.getItem('token')
    const role = localStorage.getItem('role')
    if (!token) {
      router.push('/login')
      return
    }
    setUserRole(role || '')
    loadPenjualans()
  }, [page, startDate, endDate, router])

  const loadPenjualans = async () => {
    setLoading(true)
    try {
      const response = await penjualanService.getAll(page, 10, startDate, endDate)
      setPenjualans(response.data)
      if (response.meta) {
        setTotalPages(Math.ceil(response.meta.total / response.meta.limit))
      }
    } catch (error) {
      console.error('Failed to load penjualan:', error)
    } finally {
      setLoading(false)
    }
  }

  const loadBarangs = async () => {
    try {
      const response = await barangService.getWithStok('', 1, 100)
      setBarangs(response.data)
    } catch (error) {
      console.error('Failed to load barangs:', error)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    
    if (editingId) {
      // Update mode - only update header
      try {
        await penjualanService.update(editingId, formData)
        setShowModal(false)
        resetForm()
        loadPenjualans()
        toast.success('Penjualan berhasil diupdate!')
      } catch (error) {
        console.error('Failed to update penjualan:', error)
        toast.error('Gagal update penjualan')
      }
      return
    }

    // Create mode - check stock
    for (const detail of details) {
      if (detail.barang_id > 0 && detail.qty > 0) {
        const barang = barangs.find(b => b.id === detail.barang_id)
        if (barang && barang.stok_akhir < detail.qty) {
          toast.error(`Stok tidak cukup untuk ${barang.nama_barang}. Tersedia: ${barang.stok_akhir}`)
          return
        }
      }
    }

    try {
      const request: CreatePenjualanRequest = {
        ...formData,
        details: details.filter(d => d.barang_id > 0 && d.qty > 0),
      }
      await penjualanService.create(request)
      setShowModal(false)
      resetForm()
      loadPenjualans()
      toast.success('Penjualan berhasil ditambahkan!')
    } catch (error: any) {
      console.error('Failed to create penjualan:', error)
      toast.error(error.response?.data?.message || 'Gagal menambahkan penjualan')
    }
  }

  const addDetail = () => {
    setDetails([...details, { barang_id: 0, qty: 0, harga: 0 }])
  }

  const removeDetail = (index: number) => {
    setDetails(details.filter((_, i) => i !== index))
  }

  const updateDetail = (index: number, field: string, value: any) => {
    const newDetails = [...details]
    newDetails[index] = { ...newDetails[index], [field]: value }
    
    if (field === 'barang_id' && value > 0) {
      const barang = barangs.find(b => b.id === value)
      if (barang) {
        newDetails[index].harga = barang.harga_jual || 0
      }
    }
    
    setDetails(newDetails)
  }

  const resetForm = () => {
    setFormData({
      no_faktur: '',
      customer: '',
    })
    setDetails([{ barang_id: 0, qty: 0, harga: 0 }])
    setEditingId(null)
  }

  const getStok = (barangId: number) => {
    const barang = barangs.find(b => b.id === barangId)
    return barang ? barang.stok_akhir : 0
  }

  const handleViewDetail = async (id: number) => {
    try {
      const response = await penjualanService.getById(id)
      setSelectedDetail(response.data)
      setShowDetailModal(true)
    } catch (error) {
      console.error('Failed to load detail:', error)
      toast.error('Gagal memuat detail')
    }
  }

  const totalNilai = details.reduce((sum, d) => sum + (d.qty * d.harga), 0)

  return (
    <div className="flex min-h-screen bg-gray-50">
      <Sidebar />
      <div className="flex-1 p-8">
        <div className="flex justify-between items-center mb-6">
          <div>
            <h1 className="text-2xl font-bold text-gray-800 tracking-tight">Penjualan</h1>
            <p className="text-gray-500 mt-1">Manage sales transactions</p>
          </div>
          {userRole === 'admin' && (
            <Button
              onClick={() => {
                resetForm()
                loadBarangs()
                setShowModal(true)
              }}
              className="flex items-center gap-2"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
              </svg>
              New Sale
            </Button>
          )}
        </div>

        {/* Filter Tanggal */}
        <div className="bg-white rounded-lg shadow-sm border border-gray-100 p-4 mb-6">
          <div className="flex items-end gap-4">
            <div className="flex-1">
              <label className="block text-sm font-semibold text-gray-700 mb-2">
                Tanggal Mulai
              </label>
              <input
                type="date"
                value={startDate}
                onChange={(e) => {
                  setStartDate(e.target.value)
                  setPage(1)
                }}
                className="w-full px-4 py-2 border-2 border-gray-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
              />
            </div>
            <div className="flex-1">
              <label className="block text-sm font-semibold text-gray-700 mb-2">
                Tanggal Akhir
              </label>
              <input
                type="date"
                value={endDate}
                onChange={(e) => {
                  setEndDate(e.target.value)
                  setPage(1)
                }}
                className="w-full px-4 py-2 border-2 border-gray-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
              />
            </div>
            <Button
              variant="secondary"
              onClick={() => {
                setStartDate('')
                setEndDate('')
                setPage(1)
              }}
              className="flex items-center gap-2"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
              </svg>
              Reset
            </Button>
          </div>
        </div>

        <div className="bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden">
          {loading ? (
            <div className="flex justify-center py-12">
              <div className="animate-spin rounded-full h-10 w-10 border-b-2 border-blue-600"></div>
            </div>
          ) : (
            <>
              <Table
                headers={['Invoice No', 'Customer', 'Items', 'Total', 'Status', 'Date', 'Actions']}
                data={penjualans}
                renderRow={(penjualan: JualHeader) => (
                  <tr key={penjualan.id} className="border-b hover:bg-gray-50">
                    <td className="px-6 py-4">{penjualan.no_faktur}</td>
                    <td className="px-6 py-4">{penjualan.customer}</td>
                    <td className="px-6 py-4 text-sm text-gray-600">{penjualan.items || '-'}</td>
                    <td className="px-6 py-4">Rp {penjualan.total.toLocaleString()}</td>
                    <td className="px-6 py-4">
                      <span className="px-2 py-1 bg-green-100 text-green-800 rounded text-sm">
                        {penjualan.status}
                      </span>
                    </td>
                    <td className="px-6 py-4">
                      {new Date(penjualan.created_at).toLocaleDateString()}
                    </td>
                    <td className="px-6 py-4">
                      <div className="flex gap-2">
                        <button
                          onClick={() => handleViewDetail(penjualan.id)}
                          className="text-green-600 hover:text-green-800 hover:bg-green-50 p-2 rounded-lg transition-all duration-200 transform hover:scale-110"
                          title="Detail"
                        >
                          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                          </svg>
                        </button>
                        {userRole === 'admin' && (
                          <>
                            <button
                              onClick={async () => {
                                setEditingId(penjualan.id)
                                setFormData({
                                  no_faktur: penjualan.no_faktur,
                                  customer: penjualan.customer,
                                })
                                setShowModal(true)
                              }}
                              className="text-blue-600 hover:text-blue-800 hover:bg-blue-50 p-2 rounded-lg transition-all duration-200 transform hover:scale-110"
                              title="Edit"
                            >
                              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                              </svg>
                            </button>
                            <button
                              onClick={async () => {
                                if (window.confirm('Apakah Anda yakin ingin menghapus penjualan ini?')) {
                                  try {
                                    await penjualanService.delete(penjualan.id)
                                    loadPenjualans()
                                    toast.success('Penjualan berhasil dihapus!')
                                  } catch (error) {
                                    console.error('Failed to delete:', error)
                                    toast.error('Gagal menghapus penjualan')
                                  }
                                }
                              }}
                              className="text-red-600 hover:text-red-800 hover:bg-red-50 p-2 rounded-lg transition-all duration-200 transform hover:scale-110"
                              title="Hapus"
                            >
                              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                              </svg>
                            </button>
                          </>
                        )}
                      </div>
                    </td>
                  </tr>
                )}
              />
              <Pagination
                currentPage={page}
                totalPages={totalPages}
                onPageChange={setPage}
              />
            </>
          )}
        </div>
      </div>

      {showModal && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 overflow-y-auto z-50 animate-fadeIn">
          <div className="bg-white rounded-xl shadow-2xl p-8 w-full max-w-4xl my-8 transform transition-all animate-slideUp">
            <h2 className="text-3xl font-bold mb-6 text-gray-800 border-b pb-3">{editingId ? 'Edit Penjualan' : 'Tambah Penjualan Baru'}</h2>
            <form onSubmit={handleSubmit}>
              <div className="grid grid-cols-2 gap-4 mb-4">
                <Input
                  label="Invoice Number"
                  value={formData.no_faktur}
                  onChange={(e) => setFormData({ ...formData, no_faktur: e.target.value })}
                  required
                />
                <Input
                  label="Customer"
                  value={formData.customer}
                  onChange={(e) => setFormData({ ...formData, customer: e.target.value })}
                  required
                />
              </div>

              {!editingId && (
                <>
                  <div className="mb-4">
                    <div className="flex justify-between items-center mb-2">
                      <h3 className="text-lg font-semibold">Items</h3>
                      <Button type="button" onClick={addDetail}>
                        Add Item
                      </Button>
                    </div>
                    {details.map((detail, index) => (
                      <div key={index} className="grid grid-cols-5 gap-2 mb-2">
                        <select
                          value={detail.barang_id}
                          onChange={(e) => updateDetail(index, 'barang_id', parseInt(e.target.value))}
                          className="px-2 py-2 border rounded"
                          required
                        >
                          <option value="0">Select Item</option>
                          {barangs.map((barang) => (
                            <option key={barang.id} value={barang.id}>
                              {barang.kode_barang} - {barang.nama_barang} (Stok: {barang.stok_akhir})
                            </option>
                          ))}
                        </select>
                        <input
                          type="number"
                          placeholder="Qty"
                          value={detail.qty || ''}
                          onChange={(e) => updateDetail(index, 'qty', parseInt(e.target.value))}
                          className="px-2 py-2 border rounded"
                          max={getStok(detail.barang_id)}
                          required
                        />
                        <input
                          type="number"
                          placeholder="Price"
                          value={detail.harga || ''}
                          onChange={(e) => updateDetail(index, 'harga', parseFloat(e.target.value))}
                          className="px-2 py-2 border rounded"
                          required
                        />
                        <div className="px-2 py-2">
                          <span className="text-sm text-gray-600">
                            Stok: {getStok(detail.barang_id)}
                          </span>
                        </div>
                        <Button
                          type="button"
                          variant="danger"
                          onClick={() => removeDetail(index)}
                          disabled={details.length === 1}
                        >
                          Remove
                        </Button>
                      </div>
                    ))}
                  </div>

                  <div className="mb-4">
                    <p className="text-lg font-bold">Total: Rp {totalNilai.toLocaleString()}</p>
                  </div>
                </>
              )}

              {editingId && (
                <div className="mb-4 p-4 bg-yellow-50 border border-yellow-200 rounded">
                  <p className="text-sm text-yellow-800">
                    <strong>Note:</strong> Only header fields (Invoice Number and Customer) can be edited. 
                    To modify items, please delete and create a new transaction.
                  </p>
                </div>
              )}

              <div className="flex justify-end space-x-2">
                <Button
                  type="button"
                  variant="secondary"
                  onClick={() => {
                    setShowModal(false)
                    resetForm()
                  }}
                >
                  Cancel
                </Button>
                <Button type="submit">{editingId ? 'Update' : 'Create'}</Button>
              </div>
            </form>
          </div>
        </div>
      )}

      {showDetailModal && selectedDetail && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 overflow-y-auto z-50 animate-fadeIn">
          <div className="bg-white rounded-xl shadow-2xl p-8 w-full max-w-4xl my-8 transform transition-all animate-slideUp">
            <div className="flex justify-between items-center mb-6 pb-4 border-b">
              <h2 className="text-3xl font-bold text-gray-800">Detail Penjualan</h2>
              <button
                onClick={() => {
                  setShowDetailModal(false)
                  setSelectedDetail(null)
                }}
                className="text-gray-500 hover:text-gray-700 hover:bg-gray-100 p-2 rounded-lg transition-all"
              >
                <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
            
            <div className="space-y-6">
              {/* Header Info */}
              <div className="grid grid-cols-2 gap-4 bg-gray-50 p-4 rounded-lg">
                <div>
                  <label className="text-sm font-semibold text-gray-600">No. Faktur</label>
                  <p className="text-lg font-medium text-gray-800">{selectedDetail.no_faktur}</p>
                </div>
                <div>
                  <label className="text-sm font-semibold text-gray-600">Customer</label>
                  <p className="text-lg font-medium text-gray-800">{selectedDetail.customer}</p>
                </div>
                <div>
                  <label className="text-sm font-semibold text-gray-600">Tanggal</label>
                  <p className="text-lg font-medium text-gray-800">
                    {new Date(selectedDetail.created_at).toLocaleDateString('id-ID')}
                  </p>
                </div>
                <div>
                  <label className="text-sm font-semibold text-gray-600">Total Nilai</label>
                  <p className="text-lg font-bold text-green-600">
                    Rp {selectedDetail.total?.toLocaleString('id-ID') || '0'}
                  </p>
                </div>
              </div>

              {/* Detail Items */}
              <div>
                <h3 className="text-xl font-bold text-gray-800 mb-4">Item Barang</h3>
                <div className="overflow-x-auto">
                  <table className="min-w-full">
                    <thead className="bg-gray-100">
                      <tr>
                        <th className="px-4 py-3 text-left text-xs font-semibold text-gray-600 uppercase">Kode</th>
                        <th className="px-4 py-3 text-left text-xs font-semibold text-gray-600 uppercase">Nama Barang</th>
                        <th className="px-4 py-3 text-right text-xs font-semibold text-gray-600 uppercase">Qty</th>
                        <th className="px-4 py-3 text-right text-xs font-semibold text-gray-600 uppercase">Harga</th>
                        <th className="px-4 py-3 text-right text-xs font-semibold text-gray-600 uppercase">Subtotal</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-200">
                      {selectedDetail.details?.map((item: any, index: number) => (
                        <tr key={index} className="hover:bg-gray-50 transition-colors">
                          <td className="px-4 py-3 text-sm text-gray-800">{item.kode_barang || '-'}</td>
                          <td className="px-4 py-3 text-sm text-gray-800">{item.nama_barang || '-'}</td>
                          <td className="px-4 py-3 text-sm text-gray-800 text-right">{item.qty?.toLocaleString('id-ID')}</td>
                          <td className="px-4 py-3 text-sm text-gray-800 text-right">
                            Rp {item.harga?.toLocaleString('id-ID')}
                          </td>
                          <td className="px-4 py-3 text-sm font-semibold text-gray-800 text-right">
                            Rp {(item.qty * item.harga)?.toLocaleString('id-ID')}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                    <tfoot className="bg-gray-100">
                      <tr>
                        <td colSpan={4} className="px-4 py-3 text-right font-bold text-gray-800">
                          Total:
                        </td>
                        <td className="px-4 py-3 text-right font-bold text-green-600 text-lg">
                          Rp {selectedDetail.total?.toLocaleString('id-ID') || '0'}
                        </td>
                      </tr>
                    </tfoot>
                  </table>
                </div>
              </div>

              <div className="flex justify-end">
                <Button
                  variant="secondary"
                  onClick={() => {
                    setShowDetailModal(false)
                    setSelectedDetail(null)
                  }}
                >
                  Tutup
                </Button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
