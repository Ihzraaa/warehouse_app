package models

import "time"

type Stok struct {
	ID        int       `json:"id"`
	BarangID  int       `json:"barang_id"`
	StokAkhir int       `json:"stok_akhir"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StokWithBarang struct {
	BarangID   int       `json:"barang_id"`
	KodeBarang string    `json:"kode_barang"`
	NamaBarang string    `json:"nama_barang"`
	Satuan     string    `json:"satuan"`
	StokAkhir  int       `json:"stok_akhir"`
	HargaBeli  float64   `json:"harga_beli"`
	HargaJual  float64   `json:"harga_jual"`
	UpdatedAt  time.Time `json:"updated_at"`
}
