package models

import "time"

// HistoryStok represents stock movement history
type HistoryStok struct {
	ID             int       `json:"id"`
	BarangID       int       `json:"barang_id"`
	UserID         int       `json:"user_id"`
	JenisTransaksi string    `json:"jenis_transaksi"` // "masuk" or "keluar"
	Jumlah         int       `json:"jumlah"`
	StokSebelum    int       `json:"stok_sebelum"`
	StokSesudah    int       `json:"stok_sesudah"`
	Keterangan     string    `json:"keterangan"`
	CreatedAt      time.Time `json:"created_at"`
}

// HistoryStokWithBarang represents history with barang details
type HistoryStokWithBarang struct {
	HistoryStok
	KodeBarang string `json:"kode_barang"`
	NamaBarang string `json:"nama_barang"`
}
