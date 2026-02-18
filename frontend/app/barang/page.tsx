'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import { toast } from 'react-toastify'
import Sidebar from '@/components/Sidebar'
import Table from '@/components/Table'
import Pagination from '@/components/Pagination'
import Button from '@/components/Button'
import Input from '@/components/Input'
import { barangService } from '@/services/barang.service'
import { Barang, CreateBarangRequest } from '@/types'

export default function BarangPage() {
  const router = useRouter()
  const [barangs, setBarangs] = useState<Barang[]>([])
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [totalPages, setTotalPages] = useState(1)
  const [loading, setLoading] = useState(true)
  const [showModal, setShowModal] = useState(false)
  const [editId, setEditId] = useState<number | null>(null)
  const [userRole, setUserRole] = useState<string>('')
  const [formData, setFormData] = useState<CreateBarangRequest>({
    kode_barang: '',
    nama_barang: '',
    harga_beli: 0,
    harga_jual: 0,
    satuan: '',
    deskripsi: '',
  })

  useEffect(() => {
    const token = localStorage.getItem('token')
    const role = localStorage.getItem('role')
    if (!token) {
      router.push('/login')
      return
    }
    setUserRole(role || '')
    loadBarangs()
  }, [page, search, router])

  const loadBarangs = async () => {
    setLoading(true)
    try {
      const response = await barangService.getAll(search, page, 10)
      setBarangs(response.data)
      if (response.meta) {
        setTotalPages(Math.ceil(response.meta.total / response.meta.limit))
      }
    } catch (error) {
      console.error('Failed to load barang:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      if (editId) {
        await barangService.update(editId, formData)
        toast.success('Barang berhasil diupdate!')
      } else {
        await barangService.create(formData)
        toast.success('Barang berhasil ditambahkan!')
      }
      setShowModal(false)
      resetForm()
      loadBarangs()
    } catch (error) {
      console.error('Failed to save barang:', error)
      toast.error('Gagal menyimpan barang')
    }
  }

  const handleEdit = (barang: Barang) => {
    setEditId(barang.id)
    setFormData({
      kode_barang: barang.kode_barang,
      nama_barang: barang.nama_barang,
      harga_beli: barang.harga_beli,
      harga_jual: barang.harga_jual,
      satuan: barang.satuan,
      deskripsi: barang.deskripsi,
    })
    setShowModal(true)
  }

  const handleDelete = async (id: number) => {
    if (window.confirm('Apakah Anda yakin ingin menghapus barang ini?')) {
      try {
        await barangService.delete(id)
        loadBarangs()
        toast.success('Barang berhasil dihapus!')
      } catch (error) {
        console.error('Failed to delete barang:', error)
        toast.error('Gagal menghapus barang')
      }
    }
  }

  const resetForm = () => {
    setEditId(null)
    setFormData({
      kode_barang: '',
      nama_barang: '',
      harga_beli: 0,
      harga_jual: 0,
      satuan: '',
      deskripsi: '',
    })
  }

  return (
    <div className="flex min-h-screen bg-gray-50">
      <Sidebar />
      <div className="flex-1 p-8">
        <div className="flex justify-between items-center mb-8">
          <div>
            <h1 className="text-2xl font-bold text-gray-800 tracking-tight">Master Barang</h1>
            <p className="text-gray-500 mt-1">Manage your inventory items</p>
          </div>
          {userRole === 'admin' && (
            <Button
              onClick={() => {
                resetForm()
                setShowModal(true)
              }}
              className="flex items-center gap-2"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
              </svg>
              Add New Item
            </Button>
          )}
        </div>

        <div className="mb-6 relative">
          <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
            <svg className="h-5 w-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
          </div>
          <input
            type="text"
            placeholder="Search items by name or code..."
            value={search}
            onChange={(e) => {
              setSearch(e.target.value)
              setPage(1)
            }}
            className="pl-10 pr-4 py-3 border border-gray-200 rounded-lg w-full md:w-96 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all shadow-sm"
          />
        </div>

        <div className="bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden">
          {loading ? (
            <div className="flex justify-center py-12">
              <div className="animate-spin rounded-full h-10 w-10 border-b-2 border-blue-600"></div>
            </div>
          ) : (
            <>
              <Table
                headers={userRole === 'admin' ? ['Code', 'Name', 'Buy Price', 'Sell Price', 'Unit', 'Actions'] : ['Code', 'Name', 'Buy Price', 'Sell Price', 'Unit']}
                data={barangs}
                renderRow={(barang: Barang) => (
                  <tr key={barang.id} className="border-b hover:bg-gray-50">
                    <td className="px-6 py-4">{barang.kode_barang}</td>
                    <td className="px-6 py-4">{barang.nama_barang}</td>
                    <td className="px-6 py-4">Rp {barang.harga_beli.toLocaleString()}</td>
                    <td className="px-6 py-4">Rp {barang.harga_jual.toLocaleString()}</td>
                    <td className="px-6 py-4">{barang.satuan}</td>
                    {userRole === 'admin' && (
                      <td className="px-6 py-4">
                        <div className="flex gap-3">
                          <button
                            onClick={() => handleEdit(barang)}
                            className="text-blue-600 hover:text-blue-800 hover:bg-blue-50 p-2 rounded-lg transition-all duration-200 transform hover:scale-110"
                            title="Edit"
                          >
                            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                            </svg>
                          </button>
                          <button
                            onClick={() => handleDelete(barang.id)}
                            className="text-red-600 hover:text-red-800 hover:bg-red-50 p-2 rounded-lg transition-all duration-200 transform hover:scale-110"
                            title="Hapus"
                          >
                            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                            </svg>
                          </button>
                        </div>
                      </td>
                    )}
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
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50 animate-fadeIn">
          <div className="bg-white rounded-xl shadow-2xl p-8 w-full max-w-2xl transform transition-all animate-slideUp">
            <h2 className="text-3xl font-bold mb-6 text-gray-800 border-b pb-3">
              {editId ? 'Edit Barang' : 'Tambah Barang Baru'}
            </h2>
            <form onSubmit={handleSubmit}>
              <div className="grid grid-cols-2 gap-4">
                <Input
                  label="Code"
                  value={formData.kode_barang}
                  onChange={(e) => setFormData({ ...formData, kode_barang: e.target.value })}
                  required
                />
                <Input
                  label="Name"
                  value={formData.nama_barang}
                  onChange={(e) => setFormData({ ...formData, nama_barang: e.target.value })}
                  required
                />
                <Input
                  label="Unit"
                  value={formData.satuan}
                  onChange={(e) => setFormData({ ...formData, satuan: e.target.value })}
                  required
                />
                <Input
                  label="Buy Price"
                  type="number"
                  prefix="Rp"
                  value={formData.harga_beli}
                  onChange={(e) => setFormData({ ...formData, harga_beli: parseFloat(e.target.value) })}
                  required
                />
                <Input
                  label="Sell Price"
                  type="number"
                  prefix="Rp"
                  value={formData.harga_jual}
                  onChange={(e) => setFormData({ ...formData, harga_jual: parseFloat(e.target.value) })}
                  required
                />
              </div>
              <div className="mb-4">
                <label className="block text-sm font-semibold text-gray-700 mb-2">
                  Description
                </label>
                <textarea
                  value={formData.deskripsi}
                  onChange={(e) => setFormData({ ...formData, deskripsi: e.target.value })}
                  className="w-full px-4 py-3 border-2 border-gray-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-200 shadow-sm hover:border-blue-300"
                  rows={3}
                />
              </div>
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
                <Button type="submit">
                  {editId ? 'Update' : 'Create'}
                </Button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}
