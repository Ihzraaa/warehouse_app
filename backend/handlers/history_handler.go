package handlers

import (
	"net/http"
	"strconv"

	"backend/repositories"
	"backend/utils"

	"github.com/go-chi/chi/v5"
)

type HistoryHandler struct {
	repo *repositories.StokRepository
}

func NewHistoryHandler(repo *repositories.StokRepository) *HistoryHandler {
	return &HistoryHandler{repo: repo}
}

// GetAll godoc
// @Summary Get all stock history
// @Description Get complete history of all stock movements
// @Tags History
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} models.Response{data=[]models.HistoryStokWithBarang}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /history-stok [get]
func (h *HistoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	histories, total, err := h.repo.GetHistory(page, limit)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch history")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", histories, page, limit, total)
}

// GetByBarang godoc
// @Summary Get stock history by barang
// @Description Get stock movement history for a specific barang
// @Tags History
// @Accept json
// @Produce json
// @Param barang_id path int true "Barang ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} models.Response{data=[]models.HistoryStokWithBarang}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /history-stok/{barang_id} [get]
func (h *HistoryHandler) GetByBarang(w http.ResponseWriter, r *http.Request) {
	barangID, _ := strconv.Atoi(chi.URLParam(r, "barang_id"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	histories, total, err := h.repo.GetHistoryByBarangID(barangID, page, limit)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch history")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", histories, page, limit, total)
}
