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

// [Analogi: Petugas pencatat barang masuk yang menerima dan menyimpan data produk baru ke dalam sistem]
// [Materi 18: Menangani proses pembuatan data produk baru ke database menggunakan GORM]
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

// [Analogi: Petugas gudang yang memperbarui informasi data barang yang sudah ada berdasarkan ID]
// Materi 18: Menangani proses pembaruan data produk berdasarkan ID di database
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

// [Analogi: Petugas penghapus arsip yang mengeluarkan data barang dari sistem gudang secara permanen]
// Materi 18: Menangani proses penghapusan data produk berdasarkan ID dari database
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

// [Analogi: Rak arsip khusus untuk mengambil satu berkas spesifik berdasarkan nomor ID dokumen]
// Materi Task 8: Mengambil detail produk berdasarkan ID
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

// [Analogi: Buku katalog toko yang dilengkapi halaman (pagination) dan indeks pencarian nama (search)]
// Materi Task 8: Mengambil daftar produk dengan fitur Pagination dan Search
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
