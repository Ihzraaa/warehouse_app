'use client'

import Link from 'next/link'
import { usePathname, useRouter } from 'next/navigation'
import { authService } from '@/services/auth.service'

export default function Sidebar() {
  const pathname = usePathname()
  const router = useRouter()

  const handleLogout = () => {
    authService.logout()
    router.push('/login')
  }

  const isActive = (path: string) => {
    return pathname === path 
      ? 'bg-blue-600/10 text-blue-600 border-r-4 border-blue-600' 
      : 'text-gray-500 hover:bg-gray-50 hover:text-gray-900'
  }

  return (
    <div className="flex flex-col w-64 bg-white border-r h-screen sticky top-0 z-40">
      <div className="flex items-center h-20 px-8 border-b">
        <div className="flex items-center gap-3">
          <div className="bg-blue-600 p-2 rounded-lg">
            <svg className="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
            </svg>
          </div>
          <h1 className="text-xl font-bold text-gray-800 tracking-tight">Warehouse</h1>
        </div>
      </div>
      
      <nav className="flex-1 px-4 py-6 space-y-1 overflow-y-auto">
        <p className="px-4 text-xs font-semibold text-gray-400 uppercase tracking-wider mb-4">Menu</p>
        
        <Link
          href="/dashboard"
          className={`group flex items-center px-4 py-3 text-sm font-medium rounded-lg transition-colors duration-200 ${isActive('/dashboard')}`}
        >
          <svg className={`w-5 h-5 mr-3 transition-colors ${pathname === '/dashboard' ? 'text-blue-600' : 'text-gray-400 group-hover:text-gray-500'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z" />
          </svg>
          Dashboard
        </Link>

        <Link
          href="/barang"
          className={`group flex items-center px-4 py-3 text-sm font-medium rounded-lg transition-colors duration-200 ${isActive('/barang')}`}
        >
          <svg className={`w-5 h-5 mr-3 transition-colors ${pathname === '/barang' ? 'text-blue-600' : 'text-gray-400 group-hover:text-gray-500'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
          </svg>
          Barang
        </Link>

        <Link
          href="/stok"
          className={`group flex items-center px-4 py-3 text-sm font-medium rounded-lg transition-colors duration-200 ${isActive('/stok')}`}
        >
          <svg className={`w-5 h-5 mr-3 transition-colors ${pathname === '/stok' ? 'text-blue-600' : 'text-gray-400 group-hover:text-gray-500'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01" />
          </svg>
          Stok
        </Link>

        <p className="px-4 text-xs font-semibold text-gray-400 uppercase tracking-wider mt-8 mb-4">Transactions</p>

        <Link
          href="/pembelian"
          className={`group flex items-center px-4 py-3 text-sm font-medium rounded-lg transition-colors duration-200 ${isActive('/pembelian')}`}
        >
          <svg className={`w-5 h-5 mr-3 transition-colors ${pathname === '/pembelian' ? 'text-blue-600' : 'text-gray-400 group-hover:text-gray-500'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H17m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 11-4 0 2 2 0 014 0z" />
          </svg>
          Pembelian
        </Link>

        <Link
          href="/penjualan"
          className={`group flex items-center px-4 py-3 text-sm font-medium rounded-lg transition-colors duration-200 ${isActive('/penjualan')}`}
        >
          <svg className={`w-5 h-5 mr-3 transition-colors ${pathname === '/penjualan' ? 'text-blue-600' : 'text-gray-400 group-hover:text-gray-500'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 9V7a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2m2 4h10a2 2 0 002-2v-6a2 2 0 00-2-2H9a2 2 0 00-2 2v6a2 2 0 002 2zm7-5a2 2 0 11-4 0 2 2 0 014 0z" />
          </svg>
          Penjualan
        </Link>

        <p className="px-4 text-xs font-semibold text-gray-400 uppercase tracking-wider mt-8 mb-4">Reports</p>

        <Link
          href="/laporan"
          className={`group flex items-center px-4 py-3 text-sm font-medium rounded-lg transition-colors duration-200 ${isActive('/laporan')}`}
        >
          <svg className={`w-5 h-5 mr-3 transition-colors ${pathname === '/laporan' ? 'text-blue-600' : 'text-gray-400 group-hover:text-gray-500'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 17v-2m3 2v-4m3 4v-6m2 10H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
          </svg>
          Laporan
        </Link>
      </nav>

      <div className="p-4 border-t border-gray-100 bg-gray-50">
        <button
          onClick={handleLogout}
          className="flex items-center w-full px-4 py-2 text-sm font-medium text-red-600 hover:bg-red-50 rounded-lg transition-all duration-200"
        >
          <svg className="w-5 h-5 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
          </svg>
          Sign Out
        </button>
      </div>
    </div>
  )
}
