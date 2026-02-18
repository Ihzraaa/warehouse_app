package models

import "time"

type Barang struct {
	ID          int       `json:"id"`
	KodeBarang  string    `json:"kode_barang"`
	NamaBarang  string    `json:"nama_barang"`
	Deskripsi   string    `json:"deskripsi"`
	Satuan      string    `json:"satuan"`
	HargaBeli   float64   `json:"harga_beli"`
	HargaJual   float64   `json:"harga_jual"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type BarangWithStok struct {
	Barang
	StokAkhir int `json:"stok_akhir"`
}

type CreateBarangRequest struct {
	KodeBarang string  `json:"kode_barang" validate:"required,min=3,max=20"`
	NamaBarang string  `json:"nama_barang" validate:"required,min=3,max=100"`
	Deskripsi  string  `json:"deskripsi" validate:"max=500"`
	Satuan     string  `json:"satuan" validate:"required,min=1,max=20"`
	HargaBeli  float64 `json:"harga_beli" validate:"required,gt=0"`
	HargaJual  float64 `json:"harga_jual" validate:"required,gt=0"`
}
