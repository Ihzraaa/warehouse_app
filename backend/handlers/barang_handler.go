package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"backend/models"
	"backend/repositories"
	"backend/utils"

	"github.com/go-chi/chi/v5"
)

type BarangHandler struct {
	barangRepo *repositories.BarangRepository
	stokRepo   *repositories.StokRepository
}

func NewBarangHandler(barangRepo *repositories.BarangRepository, stokRepo *repositories.StokRepository) *BarangHandler {
	return &BarangHandler{barangRepo: barangRepo, stokRepo: stokRepo}
}

// GetAll godoc
// @Summary Get all barang with search and pagination
// @Description Get paginated list of barang (items) with optional search filter
// @Description
// @Description **Search & Pagination Features:**
// @Description - Search by `kode_barang` or `nama_barang` (case-insensitive)
// @Description - Pagination with page number and items per page
// @Description - Returns metadata with total count for pagination UI
// @Description
// @Description **Query Parameters:**
// @Description - `search`: Filter barang by code or name (optional)
// @Description - `page`: Page number, starts from 1 (default: 1)
// @Description - `limit`: Number of items per page (default: 10)
// @Description
// @Description **Example Usage:**
// @Description - `/api/barang?search=laptop&page=1&limit=10`
// @Description - `/api/barang?page=2&limit=20`
// @Tags Barang
// @Accept json
// @Produce json
// @Param search query string false "Search by kode_barang or nama_barang (case-insensitive)" example(laptop)
// @Param page query int false "Page number (starts from 1)" default(1) minimum(1) example(1)
// @Param limit query int false "Items per page" default(10) minimum(1) maximum(100) example(10)
// @Success 200 {object} models.Response{data=[]models.Barang,meta=models.Meta} "Success with pagination metadata"
// @Failure 500 {object} models.Response{success=bool,message=string} "Internal server error"
// @Security BearerAuth
// @Router /barang [get]
func (h *BarangHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	barangs, total, err := h.barangRepo.GetAll(search, page, limit)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", barangs, page, limit, total)
}

// GetByID godoc
// @Summary Get barang by ID
// @Description Get detailed information of a specific barang
// @Tags Barang
// @Accept json
// @Produce json
// @Param id path int true "Barang ID"
// @Success 200 {object} models.Response{data=models.Barang}
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /barang/{id} [get]
func (h *BarangHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	barang, err := h.barangRepo.GetByID(id)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, "Barang not found")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Success", barang)
}

// Create godoc
// @Summary Create new barang
// @Description Add new barang (item) to inventory
// @Tags Barang
// @Accept json
// @Produce json
// @Param barang body models.CreateBarangRequest true "Barang data"
// @Success 201 {object} models.Response{data=map[string]int}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /barang [post]
func (h *BarangHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateBarangRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if !utils.ValidateAndRespond(w, &req) {
		return
	}

	id, err := h.barangRepo.Create(&req)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create barang")
		return
	}

	utils.RespondSuccess(w, http.StatusCreated, "Barang created successfully", map[string]int{"id": id})
}

// Update godoc
// @Summary Update barang
// @Description Update existing barang information
// @Tags Barang
// @Accept json
// @Produce json
// @Param id path int true "Barang ID"
// @Param barang body models.CreateBarangRequest true "Updated barang data"
// @Success 200 {object} models.Response
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /barang/{id} [put]
func (h *BarangHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var req models.CreateBarangRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if !utils.ValidateAndRespond(w, &req) {
		return
	}

	if err := h.barangRepo.Update(id, &req); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update barang")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Barang updated successfully", nil)
}

// Delete godoc
// @Summary Delete barang
// @Description Remove barang from inventory
// @Tags Barang
// @Accept json
// @Produce json
// @Param id path int true "Barang ID"
// @Success 200 {object} models.Response
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /barang/{id} [delete]
func (h *BarangHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	if err := h.barangRepo.Delete(id); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete barang")
		return
	}

	utils.RespondSuccess(w, http.StatusOK, "Barang deleted successfully", nil)
}

// GetStok godoc
// @Summary Get barang with stock information
// @Description Get list of all barang including their stock levels
// @Tags Barang
// @Accept json
// @Produce json
// @Param search query string false "Search by kode or nama barang"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} models.Response{data=[]models.BarangWithStok}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /barang/stok [get]
func (h *BarangHandler) GetStok(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	barangs, total, err := h.barangRepo.GetWithStok(search, page, limit)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch data")
		return
	}

	utils.RespondWithMeta(w, http.StatusOK, "Success", barangs, page, limit, total)
}
