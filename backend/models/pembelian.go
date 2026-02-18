package models

import "time"

type BeliHeader struct {
	ID        int       `json:"id"`
	NoFaktur  string    `json:"no_faktur"`
	Supplier  string    `json:"supplier"`
	Total     float64   `json:"total"`
	UserID    int       `json:"user_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Items     string    `json:"items,omitempty"`
	TotalQty  int       `json:"total_qty,omitempty"`
}

type BeliDetail struct {
	ID           int     `json:"id"`
	BeliHeaderID int     `json:"beli_header_id"`
	BarangID     int     `json:"barang_id"`
	Qty          int     `json:"qty"`
	Harga        float64 `json:"harga"`
	Subtotal     float64 `json:"subtotal"`
}

type CreatePembelianRequest struct {
	NoFaktur string                  `json:"no_faktur" validate:"required,min=3,max=50"`
	Supplier string                  `json:"supplier" validate:"required,min=3,max=100"`
	Details  []CreatePembelianDetail `json:"details" validate:"required,min=1,dive"`
}

type CreatePembelianDetail struct {
	BarangID int     `json:"barang_id" validate:"required,gt=0"`
	Qty      int     `json:"qty" validate:"required,gt=0"`
	Harga    float64 `json:"harga" validate:"required,gt=0"`
}

type PembelianWithDetails struct {
	BeliHeader
	Details []BeliDetailWithBarang `json:"details"`
}

type BeliDetailWithBarang struct {
	BeliDetail
	KodeBarang string `json:"kode_barang"`
	NamaBarang string `json:"nama_barang"`
	Satuan     string `json:"satuan"`
}
