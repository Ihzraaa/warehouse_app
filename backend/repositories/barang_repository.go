package repositories

import (
	"backend/models"
	"database/sql"
	"fmt"
)

type BarangRepository struct {
	db *sql.DB
}

func NewBarangRepository(db *sql.DB) *BarangRepository {
	return &BarangRepository{db: db}
}

func (r *BarangRepository) GetAll(search string, page, limit int) ([]models.Barang, int, error) {
	offset := (page - 1) * limit

	query := `SELECT id, kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual, created_at, updated_at 
			  FROM master_barang WHERE 1=1`
	countQuery := `SELECT COUNT(*) FROM master_barang WHERE 1=1`

	args := []interface{}{}
	if search != "" {
		query += ` AND (nama_barang ILIKE $1 OR kode_barang ILIKE $1)`
		countQuery += ` AND (nama_barang ILIKE $1 OR kode_barang ILIKE $1)`
		args = append(args, "%"+search+"%")
	}

	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	barangs := []models.Barang{}
	for rows.Next() {
		var b models.Barang
		err := rows.Scan(&b.ID, &b.KodeBarang, &b.NamaBarang, &b.Deskripsi, &b.Satuan, &b.HargaBeli, &b.HargaJual, &b.CreatedAt, &b.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		barangs = append(barangs, b)
	}

	return barangs, total, nil
}

func (r *BarangRepository) GetByID(id int) (*models.Barang, error) {
	barang := &models.Barang{}
	query := `SELECT id, kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual, created_at, updated_at 
			  FROM master_barang WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&barang.ID, &barang.KodeBarang, &barang.NamaBarang, &barang.Deskripsi,
		&barang.Satuan, &barang.HargaBeli, &barang.HargaJual, &barang.CreatedAt, &barang.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return barang, nil
}

func (r *BarangRepository) Create(barang *models.CreateBarangRequest) (int, error) {
	query := `INSERT INTO master_barang (kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual) 
			  VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`

	var id int
	err := r.db.QueryRow(query, barang.KodeBarang, barang.NamaBarang, barang.Deskripsi, barang.Satuan, barang.HargaBeli, barang.HargaJual).Scan(&id)

	return id, err
}

func (r *BarangRepository) Update(id int, barang *models.CreateBarangRequest) error {
	query := `UPDATE master_barang SET kode_barang = $1, nama_barang = $2, deskripsi = $3, 
			  satuan = $4, harga_beli = $5, harga_jual = $6, updated_at = NOW() 
			  WHERE id = $7`

	_, err := r.db.Exec(query, barang.KodeBarang, barang.NamaBarang, barang.Deskripsi, barang.Satuan, barang.HargaBeli, barang.HargaJual, id)

	return err
}

func (r *BarangRepository) Delete(id int) error {
	query := `DELETE FROM master_barang WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *BarangRepository) GetWithStok(search string, page, limit int) ([]models.BarangWithStok, int, error) {
	offset := (page - 1) * limit

	query := `SELECT b.id, b.kode_barang, b.nama_barang, b.deskripsi, b.satuan, b.harga_beli, b.harga_jual, 
			  b.created_at, b.updated_at, COALESCE(s.stok_akhir, 0) as stok_akhir
			  FROM master_barang b
			  LEFT JOIN mstok s ON b.id = s.barang_id
			  WHERE 1=1`
	countQuery := `SELECT COUNT(*) FROM master_barang WHERE 1=1`

	args := []interface{}{}
	if search != "" {
		query += ` AND (b.nama_barang ILIKE $1 OR b.kode_barang ILIKE $1)`
		countQuery += ` AND (nama_barang ILIKE $1 OR kode_barang ILIKE $1)`
		args = append(args, "%"+search+"%")
	}

	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query += fmt.Sprintf(` ORDER BY b.created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	barangs := []models.BarangWithStok{}
	for rows.Next() {
		var b models.BarangWithStok
		err := rows.Scan(&b.ID, &b.KodeBarang, &b.NamaBarang, &b.Deskripsi, &b.Satuan, &b.HargaBeli, &b.HargaJual,
			&b.CreatedAt, &b.UpdatedAt, &b.StokAkhir)
		if err != nil {
			return nil, 0, err
		}
		barangs = append(barangs, b)
	}

	return barangs, total, nil
}
