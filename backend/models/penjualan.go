package models

import "time"

type JualHeader struct {
	ID        int       `json:"id"`
	NoFaktur  string    `json:"no_faktur"`
	Customer  string    `json:"customer"`
	Total     float64   `json:"total"`
	UserID    int       `json:"user_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Items     string    `json:"items,omitempty"`
	TotalQty  int       `json:"total_qty,omitempty"`
}

type JualDetail struct {
	ID           int     `json:"id"`
	JualHeaderID int     `json:"jual_header_id"`
	BarangID     int     `json:"barang_id"`
	Qty          int     `json:"qty"`
	Harga        float64 `json:"harga"`
	Subtotal     float64 `json:"subtotal"`
}

type CreatePenjualanRequest struct {
	NoFaktur string                  `json:"no_faktur" validate:"required,min=3,max=50"`
	Customer string                  `json:"customer" validate:"required,min=3,max=100"`
	Details  []CreatePenjualanDetail `json:"details" validate:"required,min=1,dive"`
}

type CreatePenjualanDetail struct {
	BarangID int     `json:"barang_id" validate:"required,gt=0"`
	Qty      int     `json:"qty" validate:"required,gt=0"`
	Harga    float64 `json:"harga" validate:"required,gt=0"`
}

type PenjualanWithDetails struct {
	JualHeader
	Details []JualDetailWithBarang `json:"details"`
}

type JualDetailWithBarang struct {
	JualDetail
	KodeBarang string `json:"kode_barang"`
	NamaBarang string `json:"nama_barang"`
	Satuan     string `json:"satuan"`
}
