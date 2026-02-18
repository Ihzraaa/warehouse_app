package handlers

import (
	"net/http"
	"strconv"

	"backend/repositories"
	"backend/utils"
)

type LaporanHandler struct {
	stokRepo      *repositories.StokRepository
	penjualanRepo *repositories.PenjualanRepository
	pembelianRepo *repositories.PembelianRepository
}

func NewLaporanHandler(stokRepo *repositories.StokRepository, penjualanRepo *repositories.PenjualanRepository, pembelianRepo *repositories.PembelianRepository) *LaporanHandler {
	return &LaporanHandler{
		stokRepo:      stokRepo,
		penjualanRepo: penjualanRepo,
		pembelianRepo: pembelianRepo,
	}
}

// GetLaporanStok godoc
// @Summary Get stock report
// @Description Get end-of-period stock report for all items
// @Tags Laporan
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} models.Response{data=map[string]interface{}}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /laporan/stok [get]
func (h *LaporanHandler) GetLaporanStok(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	stok, total, err := h.stokRepo.GetAll(page, limit)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to get stok")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Laporan stok retrieved successfully", map[string]interface{}{
		"data":  stok,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetLaporanPenjualan godoc
// @Summary Get sales report
// @Description Get sales report with optional date range filter
// @Tags Laporan
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} models.Response{data=map[string]interface{}}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /laporan/penjualan [get]
func (h *LaporanHandler) GetLaporanPenjualan(w http.ResponseWriter, r *http.Request) {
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

	penjualan, total, err := h.penjualanRepo.GetAll(page, limit, startDate, endDate)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to get penjualan")
		return
	}

	response := map[string]interface{}{
		"data":  penjualan,
		"total": total,
		"page":  page,
		"limit": limit,
	}

	if startDate != "" {
		response["start_date"] = startDate
	}
	if endDate != "" {
		response["end_date"] = endDate
	}

	utils.RespondSuccess(w, http.StatusOK, "Laporan penjualan retrieved successfully", response)
}

// GetLaporanPembelian godoc
// @Summary Get purchase report
// @Description Get purchase report with optional date range filter
// @Tags Laporan
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} models.Response{data=map[string]interface{}}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /laporan/pembelian [get]
func (h *LaporanHandler) GetLaporanPembelian(w http.ResponseWriter, r *http.Request) {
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

	pembelian, total, err := h.pembelianRepo.GetAll(page, limit, startDate, endDate)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to get pembelian")
		return
	}

	response := map[string]interface{}{
		"data":  pembelian,
		"total": total,
		"page":  page,
		"limit": limit,
	}

	if startDate != "" {
		response["start_date"] = startDate
	}
	if endDate != "" {
		response["end_date"] = endDate
	}

	utils.RespondSuccess(w, http.StatusOK, "Laporan pembelian retrieved successfully", response)
}
