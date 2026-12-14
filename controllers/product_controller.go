package controllers

import (
	"crud-mini-project/config"
	"crud-mini-project/models"
	"crud-mini-project/utils"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// [Materi 18: Menangani proses pembuatan data produk baru ke database menggunakan GORM]
//
// CreateProduct godoc
// @Summary      Create a product
// @Description  Name must not be empty, price must be greater than 0, and stock must not be negative.
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        body  body  object{name=string,description=string,price=int,stock=int,category=string}  true  "Product data"
// @Success      201  {object}  utils.APIResponse{data=models.Product}  "Product created"
// @Failure      400  {object}  utils.APIResponse  "Invalid JSON or validation failed"
// @Failure      401  {string}  string  "Missing, malformed, invalid or expired token (plain text)"
// @Failure      405  {string}  string  "Method not allowed (plain text)"
// @Failure      500  {object}  utils.APIResponse  "Database error"
// @Security     BearerAuth
// @Router       /products/create [post]
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metode HTTP tidak diizinkan.", http.StatusMethodNotAllowed)
		return
	}

	var product models.Product

	//err := json.NewDecoder(r.Body).Decode(&product)
	//if err != nil {
	//	http.Error(w, "Format data JSON tidak valid", http.StatusBadRequest)
	//	return
	//}

	// Status json tidak valid
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		utils.SendJSONError(w, http.StatusBadRequest, "Status json tidak valid.")
		return
	}

	//TASK 9: Penambahan validasi
	//Validasi gagal: Nama produk tidak boleh kosong
	if utils.IsEmpty(product.Name) {
		utils.SendJSONError(w, http.StatusBadRequest, "Validasi gagal: Nama produk tidak boleh kosong.")
		return
	}

	//Validasi gagal: Harga produk harus lebih dari 0
	if product.Price <= 0 {
		utils.SendJSONError(w, http.StatusBadRequest, "Validasi gagal: Harga produk harus lebih dari 0.")
		return
	}

	//Validasi gagal: Stok produk tidak boleh bernilai negatif
	if product.Stock < 0 {
		utils.SendJSONError(w, http.StatusBadRequest, "Validasi gagal: Stok produk tidak boleh bernilai negatif.")
		return
	}

	// [Analogi: Memasukan data barang fisik ke lemari arsip pusat]
	result := config.DB.Create(&product)
	if result.Error != nil {
		utils.SendJSONError(w, http.StatusInternalServerError, "Gagal menyimpan produk ke database.")
		return
	}

	utils.SendJSONSuccess(w, http.StatusCreated, "Produk berhasil ditambahkan!", product)
}

// Materi 18: Menangani proses pembaruan data produk berdasarkan ID di database
//
// UpdateProduct godoc
// @Summary      Update a product
// @Description  Updates name, description, price and stock. Category is not updated.
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id    path  int  true  "Product ID"
// @Param        body  body  object{name=string,description=string,price=int,stock=int}  true  "Product data"
// @Success      200  {object}  utils.APIResponse{data=models.Product}  "Product updated"
// @Failure      400  {object}  utils.APIResponse  "Invalid ID, product not found, or invalid JSON"
// @Failure      401  {string}  string  "Missing, malformed, invalid or expired token (plain text)"
// @Failure      405  {object}  utils.APIResponse  "Method not allowed"
// @Security     BearerAuth
// @Router       /products/update/{id} [put]
func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		utils.SendJSONError(w, http.StatusMethodNotAllowed, "Metode HTTP tidak diizinkan.")
		return
	}

	// Mengambil ID dari URL path (contoh: /products/1 -> ambil angka 1)
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		utils.SendJSONError(w, http.StatusBadRequest, "ID produk tidak valid.")
		return
	}

	idStr := pathParts[len(pathParts)-1]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendJSONError(w, http.StatusBadRequest, "ID produk harus berupa angka.")
		return
	}

	var existingProduct models.Product
	if err := config.DB.First(&existingProduct, id).Error; err != nil {
		utils.SendJSONError(w, http.StatusBadRequest, "Produk tidak ditemukan.")
		return
	}

	var updateData models.Product
	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		utils.SendJSONError(w, http.StatusBadRequest, "Format data JSON tidak valid.")
		return
	}

	existingProduct.Name = updateData.Name
	existingProduct.Description = updateData.Description
	existingProduct.Price = updateData.Price
	existingProduct.Stock = updateData.Stock

	config.DB.Save(&existingProduct)

	utils.SendJSONSuccess(w, http.StatusOK, "Produk berhasil diperbarui.", existingProduct)
}

// Materi 18: Menangani proses penghapusan data produk berdasarkan ID dari database
//
// DeleteProduct godoc
// @Summary      Delete a product
// @Description  Soft-deletes a product.
// @Tags         products
// @Produce      json
// @Param        id  path  int  true  "Product ID"
// @Success      200  {object}  utils.APIResponse  "Product deleted (no data field)"
// @Failure      400  {object}  utils.APIResponse  "Invalid ID"
// @Failure      401  {string}  string  "Missing, malformed, invalid or expired token (plain text)"
// @Failure      404  {object}  utils.APIResponse  "Product not found"
// @Failure      405  {object}  utils.APIResponse  "Method not allowed"
// @Security     BearerAuth
// @Router       /products/delete/{id} [delete]
func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		utils.SendJSONError(w, http.StatusMethodNotAllowed, "Metode HTTP tidak diizinkan.")
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		utils.SendJSONError(w, http.StatusBadRequest, "ID produk tidak valid.")
		return
	}

	idStr := pathParts[len(pathParts)-1]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendJSONError(w, http.StatusBadRequest, "ID produk harus berupa angka.")
		return
	}

	var product models.Product
	if err := config.DB.First(&product, id).Error; err != nil {
		utils.SendJSONError(w, http.StatusNotFound, "Produk tidak ditemukan.")
		return
	}

	config.DB.Delete(&product)

	utils.SendJSONSuccess(w, http.StatusOK, "Produk berhasil dihapus!", nil)
}

// Materi Task 8: Mengambil detail produk berdasarkan ID
//
// GetProductByID godoc
// @Summary      Get a product by ID
// @Description  Returns a single product.
// @Tags         products
// @Produce      json
// @Param        id  query  int  true  "Product ID"
// @Success      200  {object}  utils.APIResponse{data=models.Product}  "Product found"
// @Failure      400  {object}  utils.APIResponse  "Missing or non-numeric ID"
// @Failure      401  {string}  string  "Missing, malformed, invalid or expired token (plain text)"
// @Failure      404  {object}  utils.APIResponse  "Product not found"
// @Security     BearerAuth
// @Router       /products/detail [get]
func GetProductByID(w http.ResponseWriter, r *http.Request) {
	// Mengambil parameter id dari query string (contoh: /products/detail?id=1)
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		utils.SendJSONError(w, http.StatusBadRequest, "Parameter ID produk diperlukan.")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendJSONError(w, http.StatusBadRequest, "Format tidak valid.")
		return
	}

	var product models.Product
	if err := config.DB.First(&product, id).Error; err != nil {
		utils.SendJSONError(w, http.StatusNotFound, "Produk tidak ditemukan.")
		return
	}

	utils.SendJSONSuccess(w, http.StatusOK, "Data berhasil diambil.", product)
}

// Materi Task 8: Mengambil daftar produk dengan fitur Pagination dan Search
//
// GetProducts godoc
// @Summary      List products
// @Description  Returns products with pagination, name search and filters. Invalid page or limit values fall back to the defaults.
// @Tags         products
// @Produce      json
// @Param        page       query  int     false  "Page number"  default(1)
// @Param        limit      query  int     false  "Items per page"  default(10)
// @Param        search     query  string  false  "Name contains (case-sensitive)"
// @Param        category   query  string  false  "Category contains (case-insensitive)"
// @Param        min_price  query  int     false  "Minimum price"
// @Param        max_price  query  int     false  "Maximum price"
// @Success      200  {object}  map[string]interface{}  "Keys: status, page, limit, data (array of products)"
// @Failure      401  {string}  string  "Missing, malformed, invalid or expired token (plain text)"
// @Failure      500  {object}  utils.APIResponse  "Database error"
// @Security     BearerAuth
// @Router       /products [get]
func GetProducts(w http.ResponseWriter, r *http.Request) {
	var products []models.Product
	//query := config.DB.Model(&models.Product{})

	//Fitur search by name
	//search := r.URL.Query().Get("search")
	//if search != "" {
	//	query = query.Where("name ILIKE ?", "%"+search+"%")
	//}

	// 1. Parameter Pagination (Default: page 1, limit 10)
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}

	limit := 10
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}

	offset := (page - 1) * limit

	// 2. Parameter Search (Pencarian berdasarkan nama produk)
	search := r.URL.Query().Get("search")

	// Query dasar GORM
	query := config.DB.Model(&models.Product{})

	if search != "" {
		// Menggunakan ILike atau LIKE untuk pencarian case-insensitive pada nama produk
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	//Filter
	category := r.URL.Query().Get("category")
	if category != "" {
		query = query.Where("category ILIKE ?", "%"+category+"%")
	}

	minPrice := r.URL.Query().Get("min_price")
	if minPrice != "" {
		query = query.Where("price >= ?", minPrice)
	}

	maxPrice := r.URL.Query().Get("max_price")
	if maxPrice != "" {
		query = query.Where("price <= ?", maxPrice)
	}

	// Terapkan limit, offset untuk pagination, lalu ambil data
	if err := query.Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		utils.SendJSONError(w, http.StatusInternalServerError, "Gagal mengambil data produk.")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "sukses",
		"page":   page,
		"limit":  limit,
		"data":   products,
	})

	utils.SendJSONPagination(w, http.StatusOK, page, limit, products)

}
