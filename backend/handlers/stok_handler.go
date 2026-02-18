package handlers

import (
	"net/http"
	"strconv"

	"backend/repositories"
	"backend/utils"

	"github.com/go-chi/chi/v5"
)

type StokHandler struct {
	stokRepo *repositories.StokRepository
}

func NewStokHandler(stokRepo *repositories.StokRepository) *StokHandler {
	return &StokHandler{stokRepo: stokRepo}
}

// GetAll godoc
// @Summary Get all stock
// @Description Get list of all stock for all items with pagination
// @Tags Stok
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} models.Response{data=[]models.StokWithBarang}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /stok [get]
func (h *StokHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	stoks, total, err := h.stokRepo.GetAll(page, limit)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", stoks, page, limit, total)
}

// GetByBarangID godoc
// @Summary Get stock by barang ID
// @Description Get current stock level for a specific barang
// @Tags Stok
// @Accept json
// @Produce json
// @Param barang_id path int true "Barang ID"
// @Success 200 {object} models.Response{data=models.Stok}
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /stok/{barang_id} [get]
func (h *StokHandler) GetByBarangID(w http.ResponseWriter, r *http.Request) {
	barangID, _ := strconv.Atoi(chi.URLParam(r, "barang_id"))

	stok, err := h.stokRepo.GetByBarangID(barangID)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, "Stok not found")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Success", stok)
}

func (h *StokHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	histories, total, err := h.stokRepo.GetHistory(page, limit)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", histories, page, limit, total)
}

func (h *StokHandler) GetHistoryByBarangID(w http.ResponseWriter, r *http.Request) {
	barangID, _ := strconv.Atoi(chi.URLParam(r, "barang_id"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	histories, total, err := h.stokRepo.GetHistoryByBarangID(barangID, page, limit)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", histories, page, limit, total)
}
