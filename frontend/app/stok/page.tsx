'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import Sidebar from '@/components/Sidebar'
import Table from '@/components/Table'
import Pagination from '@/components/Pagination'
import Button from '@/components/Button'
import { stokService } from '@/services/stok.service'
import { StokWithBarang, HistoryStokWithBarang } from '@/types'

export default function StokPage() {
  const router = useRouter()
  const [activeTab, setActiveTab] = useState<'stok' | 'history'>('stok')
  const [stoks, setStoks] = useState<StokWithBarang[]>([])
  const [histories, setHistories] = useState<HistoryStokWithBarang[]>([])
  const [page, setPage] = useState(1)
  const [totalPages, setTotalPages] = useState(1)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const token = localStorage.getItem('token')
    if (!token) {
      router.push('/login')
      return
    }
    loadData()
  }, [page, activeTab, router])

  const loadData = async () => {
    setLoading(true)
    try {
      if (activeTab === 'stok') {
        const response = await stokService.getAll(page, 10)
        setStoks(response.data)
        if (response.meta) {
          setTotalPages(Math.ceil(response.meta.total / response.meta.limit))
        }
      } else {
        const response = await stokService.getHistory(page, 10)
        setHistories(response.data)
        if (response.meta) {
          setTotalPages(Math.ceil(response.meta.total / response.meta.limit))
        }
      }
    } catch (error) {
      console.error('Failed to load data:', error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex min-h-screen bg-gray-50">
      <Sidebar />
      <div className="flex-1 p-8">
        <div className="flex justify-between items-center mb-8">
          <div>
            <h1 className="text-2xl font-bold text-gray-800 tracking-tight">Stock Management</h1>
            <p className="text-gray-500 mt-1">Monitor stock levels and history</p>
          </div>
          
          <div className="flex bg-white p-1 rounded-lg border border-gray-200">
            <button
              onClick={() => {
                setActiveTab('stok')
                setPage(1)
              }}
              className={`px-4 py-2 text-sm font-medium rounded-md transition-all ${
                activeTab === 'stok'
                  ? 'bg-blue-600 text-white shadow-sm'
                  : 'text-gray-500 hover:text-gray-700 hover:bg-gray-50'
              }`}
            >
              Current Stock
            </button>
            <button
              onClick={() => {
                setActiveTab('history')
                setPage(1)
              }}
              className={`px-4 py-2 text-sm font-medium rounded-md transition-all ${
                activeTab === 'history'
                  ? 'bg-blue-600 text-white shadow-sm'
                  : 'text-gray-500 hover:text-gray-700 hover:bg-gray-50'
              }`}
            >
              History Log
            </button>
          </div>
        </div>

        <div className="bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden">
          {loading ? (
            <div className="flex justify-center py-12">
              <div className="animate-spin rounded-full h-10 w-10 border-b-2 border-blue-600"></div>
            </div>
          ) : activeTab === 'stok' ? (
            <>
              <Table
                headers={['Item Code', 'Item Name', 'Unit', 'Current Stock', 'Last Update']}
                data={stoks}
                renderRow={(stok: StokWithBarang) => (
                  <tr key={stok.barang_id} className="border-b hover:bg-gray-50">
                    <td className="px-6 py-4">{stok.kode_barang}</td>
                    <td className="px-6 py-4">{stok.nama_barang}</td>
                    <td className="px-6 py-4">{stok.satuan}</td>
                    <td className="px-6 py-4 font-bold">{stok.stok_akhir}</td>
                    <td className="px-6 py-4">
                      {new Date(stok.updated_at).toLocaleDateString()}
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
          ) : (
            <>
              <Table
                headers={['Item', 'Type', 'Qty', 'Before', 'After', 'Notes', 'Date']}
                data={histories}
                renderRow={(history: HistoryStokWithBarang) => (
                  <tr key={history.id} className="border-b hover:bg-gray-50">
                    <td className="px-6 py-4">
                      <div>
                        <div className="font-medium">{history.nama_barang}</div>
                        <div className="text-sm text-gray-500">{history.kode_barang}</div>
                      </div>
                    </td>
                    <td className="px-6 py-4">
                      <span
                        className={`inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold border ${
                          history.jenis_transaksi === 'masuk'
                            ? 'bg-green-100 text-green-700 border-green-200'
                            : 'bg-red-100 text-red-700 border-red-200'
                        }`}
                      >
                        <span className="mr-1 text-base font-bold">
                          {history.jenis_transaksi === 'masuk' ? '+' : '-'}
                        </span>
                        {history.jenis_transaksi === 'masuk' ? 'Stock In' : 'Stock Out'}
                      </span>
                    </td>
                    <td className="px-6 py-4">{history.jumlah}</td>
                    <td className="px-6 py-4">{history.stok_sebelum}</td>
                    <td className="px-6 py-4">{history.stok_sesudah}</td>
                    <td className="px-6 py-4">{history.keterangan}</td>
                    <td className="px-6 py-4">
                      {new Date(history.created_at).toLocaleDateString()}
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
    </div>
  )
}
