package repositories

import (
	"backend/models"
	"database/sql"
)

type StokRepository struct {
	db *sql.DB
}

func NewStokRepository(db *sql.DB) *StokRepository {
	return &StokRepository{db: db}
}

func (r *StokRepository) GetAll(page, limit int) ([]models.StokWithBarang, int, error) {
	offset := (page - 1) * limit

	countQuery := `SELECT COUNT(*) FROM mstok`
	var total int
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT s.id, s.barang_id, b.kode_barang, b.nama_barang, b.satuan, b.harga_beli, b.harga_jual, s.stok_akhir, s.updated_at
			  FROM mstok s
			  JOIN master_barang b ON s.barang_id = b.id
			  ORDER BY s.updated_at DESC
			  LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	stoks := []models.StokWithBarang{}
	for rows.Next() {
		var s struct {
			ID         int
			BarangID   int
			KodeBarang string
			NamaBarang string
			Satuan     string
			HargaBeli  float64
			HargaJual  float64
			StokAkhir  int
			UpdatedAt  string
		}
		err := rows.Scan(&s.ID, &s.BarangID, &s.KodeBarang, &s.NamaBarang, &s.Satuan, &s.HargaBeli, &s.HargaJual, &s.StokAkhir, &s.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		stoks = append(stoks, models.StokWithBarang{
			BarangID:   s.BarangID,
			KodeBarang: s.KodeBarang,
			NamaBarang: s.NamaBarang,
			Satuan:     s.Satuan,
			StokAkhir:  s.StokAkhir,
			HargaBeli:  s.HargaBeli,
			HargaJual:  s.HargaJual,
		})
	}

	return stoks, total, nil
}

func (r *StokRepository) GetByBarangID(barangID int) (*models.Stok, error) {
	stok := &models.Stok{}
	query := `SELECT id, barang_id, stok_akhir, updated_at FROM mstok WHERE barang_id = $1`

	err := r.db.QueryRow(query, barangID).Scan(&stok.ID, &stok.BarangID, &stok.StokAkhir, &stok.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return stok, nil
}

func (r *StokRepository) UpdateStok(tx *sql.Tx, barangID int, qty int) error {
	// Check if stok record exists
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM mstok WHERE barang_id = $1)`
	err := tx.QueryRow(checkQuery, barangID).Scan(&exists)
	if err != nil {
		return err
	}

	if exists {
		// Update existing record
		query := `UPDATE mstok SET stok_akhir = stok_akhir + $1, updated_at = NOW() WHERE barang_id = $2`
		_, err = tx.Exec(query, qty, barangID)
	} else {
		// Insert new record
		query := `INSERT INTO mstok (barang_id, stok_akhir, updated_at) VALUES ($1, $2, NOW())`
		_, err = tx.Exec(query, barangID, qty)
	}

	return err
}

func (r *StokRepository) InsertHistory(tx *sql.Tx, history *models.HistoryStok) error {
	query := `INSERT INTO history_stok (barang_id, user_id, jenis_transaksi, jumlah, stok_sebelum, stok_sesudah, keterangan)
			  VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := tx.Exec(query, history.BarangID, history.UserID, history.JenisTransaksi, history.Jumlah, history.StokSebelum, history.StokSesudah, history.Keterangan)
	return err
}

func (r *StokRepository) GetHistory(page, limit int) ([]models.HistoryStokWithBarang, int, error) {
	offset := (page - 1) * limit

	countQuery := `SELECT COUNT(*) FROM history_stok`
	var total int
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT h.id, h.barang_id, h.user_id, h.jenis_transaksi, h.jumlah, h.stok_sebelum, h.stok_sesudah, 
			  h.keterangan, h.created_at, b.kode_barang, b.nama_barang
			  FROM history_stok h
			  JOIN master_barang b ON h.barang_id = b.id
			  ORDER BY h.created_at DESC
			  LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	histories := []models.HistoryStokWithBarang{}
	for rows.Next() {
		var h models.HistoryStokWithBarang
		err := rows.Scan(&h.ID, &h.BarangID, &h.UserID, &h.JenisTransaksi, &h.Jumlah, &h.StokSebelum, &h.StokSesudah,
			&h.Keterangan, &h.CreatedAt, &h.KodeBarang, &h.NamaBarang)
		if err != nil {
			return nil, 0, err
		}
		histories = append(histories, h)
	}

	return histories, total, nil
}

func (r *StokRepository) GetHistoryByBarangID(barangID, page, limit int) ([]models.HistoryStok, int, error) {
	offset := (page - 1) * limit

	countQuery := `SELECT COUNT(*) FROM history_stok WHERE barang_id = $1`
	var total int
	err := r.db.QueryRow(countQuery, barangID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, barang_id, user_id, jenis_transaksi, jumlah, stok_sebelum, stok_sesudah, keterangan, created_at
			  FROM history_stok WHERE barang_id = $1
			  ORDER BY created_at DESC
			  LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(query, barangID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	histories := []models.HistoryStok{}
	for rows.Next() {
		var h models.HistoryStok
		err := rows.Scan(&h.ID, &h.BarangID, &h.UserID, &h.JenisTransaksi, &h.Jumlah, &h.StokSebelum, &h.StokSesudah, &h.Keterangan, &h.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		histories = append(histories, h)
	}

	return histories, total, nil
}

func (r *StokRepository) GetCurrentStok(tx *sql.Tx, barangID int) (int, error) {
	var stok int
	query := `SELECT COALESCE(stok_akhir, 0) FROM mstok WHERE barang_id = $1`

	err := tx.QueryRow(query, barangID).Scan(&stok)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return stok, err
}
