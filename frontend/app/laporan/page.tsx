'use client'

import { useEffect, useState } from 'react'
import { laporanService } from '@/services/laporan.service'
import Table from '@/components/Table'
import Button from '@/components/Button'
import Sidebar from '@/components/Sidebar'

export default function LaporanPage() {
  const [activeTab, setActiveTab] = useState<'stok' | 'penjualan' | 'pembelian'>('stok')
  const [data, setData] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [startDate, setStartDate] = useState('')
  const [endDate, setEndDate] = useState('')

  const limit = 10

  useEffect(() => {
    loadData()
  }, [activeTab, page])

  const loadData = async () => {
    setLoading(true)
    try {
      let response
      if (activeTab === 'stok') {
        response = await laporanService.getLaporanStok({ page, limit })
      } else if (activeTab === 'penjualan') {
        response = await laporanService.getLaporanPenjualan({
          page,
          limit,
          start_date: startDate,
          end_date: endDate,
        })
      } else {
        response = await laporanService.getLaporanPembelian({
          page,
          limit,
          start_date: startDate,
          end_date: endDate,
        })
      }
      setData(response.data.data || [])
      setTotal(response.data.total || 0)
    } catch (error) {
      console.error('Failed to load data:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleFilter = () => {
    setPage(1)
    loadData()
  }

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
    }).format(value)
  }

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('id-ID')
  }

  const getNestedValue = (obj: any, path: string) => {
    return path.split('.').reduce((acc, part) => acc?.[part], obj)
  }

  const renderStokRow = (item: any, index: number) => (
    <tr key={index} className="hover:bg-gray-50">
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.kode_barang}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.nama_barang}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.satuan}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.stok_akhir}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {formatCurrency(item.harga_beli || 0)}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {formatCurrency(item.harga_jual || 0)}
      </td>
    </tr>
  )

  const renderPenjualanRow = (item: any, index: number) => (
    <tr key={index} className="hover:bg-gray-50">
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.no_faktur}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {formatDate(item.created_at)}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.customer}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.total_qty || 0}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {formatCurrency(item.total)}
      </td>
    </tr>
  )

  const renderPembelianRow = (item: any, index: number) => (
    <tr key={index} className="hover:bg-gray-50">
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.no_faktur}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {formatDate(item.created_at)}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.supplier}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {item.total_qty || 0}
      </td>
      <td className="px-6 py-4 border-b border-gray-300 text-sm">
        {formatCurrency(item.total)}
      </td>
    </tr>
  )

  const stokHeaders = ['Kode Barang', 'Nama Barang', 'Satuan', 'Stok Akhir', 'Harga Beli', 'Harga Jual']
  const penjualanHeaders = ['No. Faktur', 'Tanggal', 'Pelanggan', 'Total Qty', 'Total Nilai']
  const pembelianHeaders = ['No. Faktur', 'Tanggal', 'Supplier', 'Total Qty', 'Total Nilai']

  return (
    <div className="flex min-h-screen bg-gray-50">
      <Sidebar />
      <div className="flex-1 p-8">
        <div className="flex justify-between items-center mb-8">
          <div>
            <h1 className="text-2xl font-bold text-gray-800 tracking-tight">Reports</h1>
            <p className="text-gray-500 mt-1">View and export reports</p>
          </div>
          
          <div className="flex bg-white p-1 rounded-lg border border-gray-200">
            <button
              className={`px-4 py-2 text-sm font-medium rounded-md transition-all ${
                activeTab === 'stok'
                  ? 'bg-blue-600 text-white shadow-sm'
                  : 'text-gray-500 hover:text-gray-700 hover:bg-gray-50'
              }`}
              onClick={() => {
                setActiveTab('stok')
                setPage(1)
              }}
            >
              Stock
            </button>
            <button
              className={`px-4 py-2 text-sm font-medium rounded-md transition-all ${
                activeTab === 'penjualan'
                  ? 'bg-blue-600 text-white shadow-sm'
                  : 'text-gray-500 hover:text-gray-700 hover:bg-gray-50'
              }`}
              onClick={() => {
                setActiveTab('penjualan')
                setPage(1)
              }}
            >
              Sales
            </button>
            <button
              className={`px-4 py-2 text-sm font-medium rounded-md transition-all ${
                activeTab === 'pembelian'
                  ? 'bg-blue-600 text-white shadow-sm'
                  : 'text-gray-500 hover:text-gray-700 hover:bg-gray-50'
              }`}
              onClick={() => {
                setActiveTab('pembelian')
                setPage(1)
              }}
            >
              Purchases
            </button>
          </div>
        </div>

        <div className="bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden p-6">
          {(activeTab === 'penjualan' || activeTab === 'pembelian') && (
            <div className="flex gap-4 mb-6 p-4 bg-gray-50 rounded-lg border border-gray-100 items-end">
              <div>
                <label className="block text-xs font-semibold text-gray-500 uppercase tracking-wider mb-2">
                  Start Date
                </label>
                <input
                  type="date"
                  value={startDate}
                  onChange={(e) => setStartDate(e.target.value)}
                  className="border border-gray-300 rounded-lg px-3 py-2 text-sm focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none"
                />
              </div>
              <div>
                <label className="block text-xs font-semibold text-gray-500 uppercase tracking-wider mb-2">
                  End Date
                </label>
                <input
                  type="date"
                  value={endDate}
                  onChange={(e) => setEndDate(e.target.value)}
                  className="border border-gray-300 rounded-lg px-3 py-2 text-sm focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none"
                />
              </div>
              <div className="flex-1"></div>
              <Button onClick={handleFilter}>Apply Filter</Button>
            </div>
          )}

          {loading ? (
             <div className="flex justify-center py-12">
              <div className="animate-spin rounded-full h-10 w-10 border-b-2 border-blue-600"></div>
            </div>
          ) : (
            <>
              <Table
                headers={
                  activeTab === 'stok'
                    ? stokHeaders
                    : activeTab === 'penjualan'
                    ? penjualanHeaders
                    : pembelianHeaders
                }
                data={data}
                renderRow={
                  activeTab === 'stok'
                    ? renderStokRow
                    : activeTab === 'penjualan'
                    ? renderPenjualanRow
                    : renderPembelianRow
                }
              />

              <div className="flex justify-between items-center mt-6">
                <div className="text-sm text-gray-600">
                  Total: {total} data
                </div>
                <div className="flex gap-2">
                  <Button
                    onClick={() => setPage((p) => Math.max(1, p - 1))}
                    disabled={page === 1}
                  >
                    Previous
                  </Button>
                  <span className="px-4 py-2">
                    Page {page} of {Math.ceil(total / limit)}
                  </span>
                  <Button
                    onClick={() => setPage((p) => p + 1)}
                    disabled={page >= Math.ceil(total / limit)}
                  >
                    Next
                  </Button>
                </div>
              </div>
            </>
          )}
        </div>
      </div>
    </div>
  )
}
