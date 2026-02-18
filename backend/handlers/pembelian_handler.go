package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"backend/models"
	"backend/repositories"
	"backend/utils"

	"github.com/go-chi/chi/v5"
)

type PembelianHandler struct {
	pembelianRepo *repositories.PembelianRepository
	barangRepo    *repositories.BarangRepository
	stokRepo      *repositories.StokRepository
}

func NewPembelianHandler(pembelianRepo *repositories.PembelianRepository, barangRepo *repositories.BarangRepository, stokRepo *repositories.StokRepository) *PembelianHandler {
	return &PembelianHandler{
		pembelianRepo: pembelianRepo,
		barangRepo:    barangRepo,
		stokRepo:      stokRepo,
	}
}

// Create godoc
// @Summary Create new pembelian
// @Description Create a new purchase transaction with details
// @Tags Pembelian
// @Accept json
// @Produce json
// @Param request body models.CreatePembelianRequest true "Pembelian data"
// @Success 201 {object} models.Response{data=map[string]int}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /pembelian [post]
func (h *PembelianHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePembelianRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	tx, err := h.pembelianRepo.BeginTx()
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	var total float64

	for _, detail := range req.Details {
		_, err := h.barangRepo.GetByID(detail.BarangID)
		if err != nil {
			utils.RespondError(w, http.StatusNotFound, "Barang not found")
			return
		}

		subtotal := float64(detail.Qty) * detail.Harga
		total += subtotal
	}

	userIDVal := r.Context().Value("user_id")
	if userIDVal == nil {
		utils.RespondError(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}
	userID, ok := userIDVal.(int)
	if !ok {
		utils.RespondError(w, http.StatusInternalServerError, "Invalid user ID type")
		return
	}

	header := models.BeliHeader{
		NoFaktur: req.NoFaktur,
		Supplier: req.Supplier,
		Total:    total,
		UserID:   userID,
		Status:   "selesai",
	}

	headerID, err := h.pembelianRepo.CreateHeader(tx, &header)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create pembelian")
		return
	}

	for _, detail := range req.Details {
		subtotal := float64(detail.Qty) * detail.Harga

		beliDetail := models.BeliDetail{
			BeliHeaderID: headerID,
			BarangID:     detail.BarangID,
			Qty:          detail.Qty,
			Harga:        detail.Harga,
			Subtotal:     subtotal,
		}

		if err := h.pembelianRepo.CreateDetail(tx, &beliDetail); err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to create detail")
			return
		}

		stokSebelum, err := h.stokRepo.GetCurrentStok(tx, detail.BarangID)
		if err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to get current stok")
			return
		}

		if err := h.stokRepo.UpdateStok(tx, detail.BarangID, detail.Qty); err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to update stok")
			return
		}

		stokSesudah := stokSebelum + detail.Qty

		history := models.HistoryStok{
			BarangID:       detail.BarangID,
			UserID:         userID,
			JenisTransaksi: "masuk",
			Jumlah:         detail.Qty,
			StokSebelum:    stokSebelum,
			StokSesudah:    stokSesudah,
			Keterangan:     "Pembelian " + req.NoFaktur,
		}

		if err := h.stokRepo.InsertHistory(tx, &history); err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to insert history")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to commit transaction")
		return
	}

	utils.RespondSuccess(w, http.StatusCreated, "Pembelian created successfully", map[string]int{"id": headerID})
}

// GetAll godoc
// @Summary Get all pembelian
// @Description Get list of all purchase transactions with pagination and optional date filter
// @Tags Pembelian
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param start_date query string false "Start date filter (YYYY-MM-DD)"
// @Param end_date query string false "End date filter (YYYY-MM-DD)"
// @Success 200 {object} models.Response{data=[]models.BeliHeader}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /pembelian [get]
func (h *PembelianHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	pembelians, total, err := h.pembelianRepo.GetAll(page, limit, startDate, endDate)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", pembelians, page, limit, total)
}

// GetByID godoc
// @Summary Get pembelian by ID
// @Description Get purchase transaction details by ID including all items
// @Tags Pembelian
// @Accept json
// @Produce json
// @Param id path int true "Pembelian ID"
// @Success 200 {object} models.Response{data=models.PembelianWithDetails}
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /pembelian/{id} [get]
func (h *PembelianHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	pembelian, err := h.pembelianRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.RespondError(w, http.StatusNotFound, "Pembelian not found")
			return
		}
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Success", pembelian)
}

// Delete godoc
// @Summary Delete pembelian
// @Description Delete purchase transaction and rollback stock changes
// @Tags Pembelian
// @Accept json
// @Produce json
// @Param id path int true "Pembelian ID"
// @Success 200 {object} models.Response
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /pembelian/{id} [delete]
func (h *PembelianHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	// Get pembelian details first to rollback stok
	pembelian, err := h.pembelianRepo.GetByID(id)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, "Pembelian not found")
		return
	}

	tx, err := h.pembelianRepo.BeginTx()
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	userIDVal := r.Context().Value("user_id")
	userID, _ := userIDVal.(int)

	// Rollback stock for each detail
	for _, detail := range pembelian.Details {
		stokSebelum, err := h.stokRepo.GetCurrentStok(tx, detail.BarangID)
		if err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to get current stok")
			return
		}

		// Kurangi stok (rollback pembelian)
		err = h.stokRepo.UpdateStok(tx, detail.BarangID, -detail.Qty)
		if err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to update stok")
			return
		}

		stokSesudah := stokSebelum - detail.Qty

		// Insert history
		history := models.HistoryStok{
			BarangID:       detail.BarangID,
			UserID:         userID,
			JenisTransaksi: "keluar",
			Jumlah:         detail.Qty,
			StokSebelum:    stokSebelum,
			StokSesudah:    stokSesudah,
			Keterangan:     "Hapus Pembelian " + pembelian.NoFaktur,
		}
		if err := h.stokRepo.InsertHistory(tx, &history); err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to insert history")
			return
		}
	}

	// Delete details
	deleteDetailQuery := `DELETE FROM beli_detail WHERE beli_header_id = $1`
	_, err = tx.Exec(deleteDetailQuery, id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete details")
		return
	}

	// Delete header
	deleteHeaderQuery := `DELETE FROM beli_header WHERE id = $1`
	_, err = tx.Exec(deleteHeaderQuery, id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete pembelian")
		return
	}

	if err := tx.Commit(); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to commit transaction")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Pembelian deleted successfully", nil)
}

// Update godoc
// @Summary Update pembelian
// @Description Update purchase transaction header (no_faktur and supplier only)
// @Tags Pembelian
// @Accept json
// @Produce json
// @Param id path int true "Pembelian ID"
// @Param request body object{no_faktur=string,supplier=string} true "Update data"
// @Success 200 {object} models.Response
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /pembelian/{id} [put]
func (h *PembelianHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, "ID is required")
		return
	}

	var req struct {
		NoFaktur string `json:"no_faktur"`
		Supplier string `json:"supplier"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.NoFaktur == "" || req.Supplier == "" {
		utils.RespondError(w, http.StatusBadRequest, "No faktur and supplier are required")
		return
	}

	query := `UPDATE beli_header SET no_faktur = $1, supplier = $2 WHERE id = $3`
	_, err := h.pembelianRepo.GetDB().Exec(query, req.NoFaktur, req.Supplier, id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update pembelian")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Pembelian updated successfully", nil)
}
