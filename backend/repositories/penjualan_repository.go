package repositories

import (
	"backend/models"
	"database/sql"
	"strconv"
)

type PenjualanRepository struct {
	db *sql.DB
}

func NewPenjualanRepository(db *sql.DB) *PenjualanRepository {
	return &PenjualanRepository{db: db}
}

func (r *PenjualanRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *PenjualanRepository) GetDB() *sql.DB {
	return r.db
}

func (r *PenjualanRepository) CreateHeader(tx *sql.Tx, header *models.JualHeader) (int, error) {
	query := `INSERT INTO jual_header (no_faktur, customer, total, user_id, status)
			  VALUES ($1, $2, $3, $4, $5) RETURNING id`

	var id int
	err := tx.QueryRow(query, header.NoFaktur, header.Customer, header.Total, header.UserID, header.Status).Scan(&id)
	return id, err
}

func (r *PenjualanRepository) CreateDetail(tx *sql.Tx, detail *models.JualDetail) error {
	query := `INSERT INTO jual_detail (jual_header_id, barang_id, qty, harga, subtotal)
			  VALUES ($1, $2, $3, $4, $5)`

	_, err := tx.Exec(query, detail.JualHeaderID, detail.BarangID, detail.Qty, detail.Harga, detail.Subtotal)
	return err
}

func (r *PenjualanRepository) GetAll(page, limit int, startDate, endDate string) ([]models.JualHeader, int, error) {
	offset := (page - 1) * limit

	// Build count query with optional date filters
	countQuery := `SELECT COUNT(*) FROM jual_header WHERE 1=1`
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
				h.id, h.no_faktur, h.customer, h.total, h.user_id, h.status, h.created_at,
				COUNT(DISTINCT d.barang_id) as item_count,
				STRING_AGG(DISTINCT b.nama_barang, ', ') as items,
				COALESCE(SUM(d.qty), 0) as total_qty
			  FROM jual_header h
			  LEFT JOIN jual_detail d ON h.id = d.jual_header_id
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

	query += ` GROUP BY h.id, h.no_faktur, h.customer, h.total, h.user_id, h.status, h.created_at
			  ORDER BY h.created_at DESC
			  LIMIT $` + strconv.Itoa(len(queryArgs)+1) + ` OFFSET $` + strconv.Itoa(len(queryArgs)+2)
	queryArgs = append(queryArgs, limit, offset)

	rows, err := r.db.Query(query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	headers := []models.JualHeader{}
	for rows.Next() {
		var h models.JualHeader
		var itemCount int
		var items sql.NullString
		err := rows.Scan(&h.ID, &h.NoFaktur, &h.Customer, &h.Total, &h.UserID, &h.Status, &h.CreatedAt, &itemCount, &items, &h.TotalQty)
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

func (r *PenjualanRepository) GetByID(id int) (*models.PenjualanWithDetails, error) {
	header := &models.JualHeader{}
	query := `SELECT id, no_faktur, customer, total, user_id, status, created_at
			  FROM jual_header WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(&header.ID, &header.NoFaktur, &header.Customer, &header.Total, &header.UserID, &header.Status, &header.CreatedAt)
	if err != nil {
		return nil, err
	}

	detailQuery := `SELECT d.id, d.jual_header_id, d.barang_id, d.qty, d.harga, d.subtotal,
					b.kode_barang, b.nama_barang, b.satuan
					FROM jual_detail d
					JOIN master_barang b ON d.barang_id = b.id
					WHERE d.jual_header_id = $1`

	rows, err := r.db.Query(detailQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	details := []models.JualDetailWithBarang{}
	for rows.Next() {
		var d models.JualDetailWithBarang
		err := rows.Scan(&d.ID, &d.JualHeaderID, &d.BarangID, &d.Qty, &d.Harga, &d.Subtotal, &d.KodeBarang, &d.NamaBarang, &d.Satuan)
		if err != nil {
			return nil, err
		}
		details = append(details, d)
	}

	return &models.PenjualanWithDetails{
		JualHeader: *header,
		Details:    details,
	}, nil
}
