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

type PenjualanHandler struct {
	penjualanRepo *repositories.PenjualanRepository
	barangRepo    *repositories.BarangRepository
	stokRepo      *repositories.StokRepository
}

func NewPenjualanHandler(penjualanRepo *repositories.PenjualanRepository, barangRepo *repositories.BarangRepository, stokRepo *repositories.StokRepository) *PenjualanHandler {
	return &PenjualanHandler{
		penjualanRepo: penjualanRepo,
		barangRepo:    barangRepo,
		stokRepo:      stokRepo,
	}
}

// Create godoc
// @Summary Create new penjualan
// @Description Create a new sales transaction with details and stock validation
// @Tags Penjualan
// @Accept json
// @Produce json
// @Param request body models.CreatePenjualanRequest true "Penjualan data"
// @Success 201 {object} models.Response{data=map[string]int}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /penjualan [post]
func (h *PenjualanHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePenjualanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	tx, err := h.penjualanRepo.BeginTx()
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

		stokSebelum, err := h.stokRepo.GetCurrentStok(tx, detail.BarangID)
		if err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to get current stok")
			return
		}

		if stokSebelum < detail.Qty {
			utils.RespondError(w, http.StatusBadRequest, "Insufficient stock")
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

	header := models.JualHeader{
		NoFaktur: req.NoFaktur,
		Customer: req.Customer,
		Total:    total,
		UserID:   userID,
		Status:   "selesai",
	}

	headerID, err := h.penjualanRepo.CreateHeader(tx, &header)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create penjualan")
		return
	}

	for _, detail := range req.Details {
		subtotal := float64(detail.Qty) * detail.Harga

		jualDetail := models.JualDetail{
			JualHeaderID: headerID,
			BarangID:     detail.BarangID,
			Qty:          detail.Qty,
			Harga:        detail.Harga,
			Subtotal:     subtotal,
		}

		if err := h.penjualanRepo.CreateDetail(tx, &jualDetail); err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to create detail")
			return
		}

		stokSebelum, err := h.stokRepo.GetCurrentStok(tx, detail.BarangID)
		if err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to get current stok")
			return
		}

		if err := h.stokRepo.UpdateStok(tx, detail.BarangID, -detail.Qty); err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to update stok")
			return
		}

		stokSesudah := stokSebelum - detail.Qty

		history := models.HistoryStok{
			BarangID:       detail.BarangID,
			UserID:         userID,
			JenisTransaksi: "keluar",
			Jumlah:         detail.Qty,
			StokSebelum:    stokSebelum,
			StokSesudah:    stokSesudah,
			Keterangan:     "Penjualan " + req.NoFaktur,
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

	utils.RespondSuccess(w, http.StatusCreated, "Penjualan created successfully", map[string]int{"id": headerID})
}

// GetAll godoc
// @Summary Get all penjualan
// @Description Get list of all sales transactions with pagination and optional date filter
// @Tags Penjualan
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param start_date query string false "Start date filter (YYYY-MM-DD)"
// @Param end_date query string false "End date filter (YYYY-MM-DD)"
// @Success 200 {object} models.Response{data=[]models.JualHeader}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /penjualan [get]
func (h *PenjualanHandler) GetAll(w http.ResponseWriter, r *http.Request) {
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

	penjualans, total, err := h.penjualanRepo.GetAll(page, limit, startDate, endDate)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", penjualans, page, limit, total)
}

// GetByID godoc
// @Summary Get penjualan by ID
// @Description Get sales transaction details by ID including all items
// @Tags Penjualan
// @Accept json
// @Produce json
// @Param id path int true "Penjualan ID"
// @Success 200 {object} models.Response{data=models.PenjualanWithDetails}
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /penjualan/{id} [get]
func (h *PenjualanHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	penjualan, err := h.penjualanRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.RespondError(w, http.StatusNotFound, "Penjualan not found")
			return
		}
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Success", penjualan)
}

// Delete godoc
// @Summary Delete penjualan
// @Description Delete sales transaction and rollback stock changes
// @Tags Penjualan
// @Accept json
// @Produce json
// @Param id path int true "Penjualan ID"
// @Success 200 {object} models.Response
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /penjualan/{id} [delete]
func (h *PenjualanHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	// Get penjualan details first to rollback stok
	penjualan, err := h.penjualanRepo.GetByID(id)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, "Penjualan not found")
		return
	}

	tx, err := h.penjualanRepo.BeginTx()
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	userIDVal := r.Context().Value("user_id")
	userID, _ := userIDVal.(int)

	// Rollback stock for each detail
	for _, detail := range penjualan.Details {
		stokSebelum, err := h.stokRepo.GetCurrentStok(tx, detail.BarangID)
		if err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to get current stok")
			return
		}

		// Tambah kembali stok (rollback penjualan)
		err = h.stokRepo.UpdateStok(tx, detail.BarangID, detail.Qty)
		if err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to update stok")
			return
		}

		stokSesudah := stokSebelum + detail.Qty

		// Insert history
		history := models.HistoryStok{
			BarangID:       detail.BarangID,
			UserID:         userID,
			JenisTransaksi: "masuk",
			Jumlah:         detail.Qty,
			StokSebelum:    stokSebelum,
			StokSesudah:    stokSesudah,
			Keterangan:     "Hapus Penjualan " + penjualan.NoFaktur,
		}
		if err := h.stokRepo.InsertHistory(tx, &history); err != nil {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to insert history")
			return
		}
	}

	// Delete details
	deleteDetailQuery := `DELETE FROM jual_detail WHERE jual_header_id = $1`
	_, err = tx.Exec(deleteDetailQuery, id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete details")
		return
	}

	// Delete header
	deleteHeaderQuery := `DELETE FROM jual_header WHERE id = $1`
	_, err = tx.Exec(deleteHeaderQuery, id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete penjualan")
		return
	}

	if err := tx.Commit(); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to commit transaction")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Penjualan deleted successfully", nil)
}

// Update godoc
// @Summary Update penjualan
// @Description Update sales transaction header (no_faktur and customer only)
// @Tags Penjualan
// @Accept json
// @Produce json
// @Param id path int true "Penjualan ID"
// @Param request body object{no_faktur=string,customer=string} true "Update data"
// @Success 200 {object} models.Response
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /penjualan/{id} [put]
func (h *PenjualanHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, "ID is required")
		return
	}

	var req struct {
		NoFaktur string `json:"no_faktur"`
		Customer string `json:"customer"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.NoFaktur == "" || req.Customer == "" {
		utils.RespondError(w, http.StatusBadRequest, "No faktur and customer are required")
		return
	}

	query := `UPDATE jual_header SET no_faktur = $1, customer = $2 WHERE id = $3`
	_, err := h.penjualanRepo.GetDB().Exec(query, req.NoFaktur, req.Customer, id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update penjualan")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Penjualan updated successfully", nil)
}
