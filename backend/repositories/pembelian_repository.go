package repositories

import (
	"backend/models"
	"database/sql"
	"strconv"
)

type PembelianRepository struct {
	db *sql.DB
}

func NewPembelianRepository(db *sql.DB) *PembelianRepository {
	return &PembelianRepository{db: db}
}

func (r *PembelianRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *PembelianRepository) GetDB() *sql.DB {
	return r.db
}

func (r *PembelianRepository) CreateHeader(tx *sql.Tx, header *models.BeliHeader) (int, error) {
	query := `INSERT INTO beli_header (no_faktur, supplier, total, user_id, status)
			  VALUES ($1, $2, $3, $4, $5) RETURNING id`

	var id int
	err := tx.QueryRow(query, header.NoFaktur, header.Supplier, header.Total, header.UserID, header.Status).Scan(&id)
	return id, err
}

func (r *PembelianRepository) CreateDetail(tx *sql.Tx, detail *models.BeliDetail) error {
	query := `INSERT INTO beli_detail (beli_header_id, barang_id, qty, harga, subtotal)
			  VALUES ($1, $2, $3, $4, $5)`

	_, err := tx.Exec(query, detail.BeliHeaderID, detail.BarangID, detail.Qty, detail.Harga, detail.Subtotal)
	return err
}

func (r *PembelianRepository) GetAll(page, limit int, startDate, endDate string) ([]models.BeliHeader, int, error) {
	offset := (page - 1) * limit

	// Build count query with optional date filters
	countQuery := `SELECT COUNT(*) FROM beli_header WHERE 1=1`
	countArgs := []interface{}{}
	if startDate != "" {
		countQuery += ` AND DATE(created_at) >= $` + strconv.Itoa(len(countArgs)+1)
		countArgs = append(countArgs, startDate)
	}
	if endDate != "" {
		countQuery += ` AND DATE(created_at) <= $` + strconv.Itoa(len(countArgs)+1)
		countArgs = append(countArgs, endDate)
	}

	var total int
	err := r.db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Build main query with optional date filters
	query := `SELECT 
				h.id, h.no_faktur, h.supplier, h.total, h.user_id, h.status, h.created_at,
				COUNT(DISTINCT d.barang_id) as item_count,
				STRING_AGG(DISTINCT b.nama_barang, ', ') as items,
				COALESCE(SUM(d.qty), 0) as total_qty
			  FROM beli_header h
			  LEFT JOIN beli_detail d ON h.id = d.beli_header_id
			  LEFT JOIN master_barang b ON d.barang_id = b.id
			  WHERE 1=1`

	queryArgs := []interface{}{}
	if startDate != "" {
		query += ` AND DATE(h.created_at) >= $` + strconv.Itoa(len(queryArgs)+1)
		queryArgs = append(queryArgs, startDate)
	}
	if endDate != "" {
		query += ` AND DATE(h.created_at) <= $` + strconv.Itoa(len(queryArgs)+1)
		queryArgs = append(queryArgs, endDate)
	}

	query += ` GROUP BY h.id, h.no_faktur, h.supplier, h.total, h.user_id, h.status, h.created_at
			  ORDER BY h.created_at DESC
			  LIMIT $` + strconv.Itoa(len(queryArgs)+1) + ` OFFSET $` + strconv.Itoa(len(queryArgs)+2)
	queryArgs = append(queryArgs, limit, offset)

	rows, err := r.db.Query(query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	headers := []models.BeliHeader{}
	for rows.Next() {
		var h models.BeliHeader
		var itemCount int
		var items sql.NullString
		err := rows.Scan(&h.ID, &h.NoFaktur, &h.Supplier, &h.Total, &h.UserID, &h.Status, &h.CreatedAt, &itemCount, &items, &h.TotalQty)
		if err != nil {
			return nil, 0, err
		}
		if items.Valid {
			h.Items = items.String
		}
		headers = append(headers, h)
	}

	return headers, total, nil
}

func (r *PembelianRepository) GetByID(id int) (*models.PembelianWithDetails, error) {
	header := &models.BeliHeader{}
	query := `SELECT id, no_faktur, supplier, total, user_id, status, created_at
			  FROM beli_header WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(&header.ID, &header.NoFaktur, &header.Supplier, &header.Total, &header.UserID, &header.Status, &header.CreatedAt)
	if err != nil {
		return nil, err
	}

	detailQuery := `SELECT d.id, d.beli_header_id, d.barang_id, d.qty, d.harga, d.subtotal,
					b.kode_barang, b.nama_barang, b.satuan
					FROM beli_detail d
					JOIN master_barang b ON d.barang_id = b.id
					WHERE d.beli_header_id = $1`

	rows, err := r.db.Query(detailQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	details := []models.BeliDetailWithBarang{}
	for rows.Next() {
		var d models.BeliDetailWithBarang
		err := rows.Scan(&d.ID, &d.BeliHeaderID, &d.BarangID, &d.Qty, &d.Harga, &d.Subtotal, &d.KodeBarang, &d.NamaBarang, &d.Satuan)
		if err != nil {
			return nil, err
		}
		details = append(details, d)
	}

	return &models.PembelianWithDetails{
		BeliHeader: *header,
		Details:    details,
	}, nil
}
