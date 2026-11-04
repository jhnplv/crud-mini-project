package main

import (
	"crud-mini-project/config"
	"crud-mini-project/controllers"
	"crud-mini-project/middleware"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	// Memuat variabel lingkungan dari file .env
	godotenv.Load()

	// Menghubungkan ke database dan menjalankan auto-migration
	config.ConnectDB()

	// Materi 16: Mendaftarkan rute endpoint /healthcheck menggunakan http.HandleFunc
	http.HandleFunc("/healthcheck", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Mengirimkan kode status HTTP 200 OK (tanda sukses)
		w.WriteHeader(http.StatusOK)

		w.Write([]byte(`{"status": "sukses", "message": "Server backend Go siap melayani!"}`))
	})

	// --- (Autentikasi & OAuth2 Google) ---
	http.HandleFunc("/register", controllers.Register)
	http.HandleFunc("/login", controllers.Login)
	http.HandleFunc("/auth/google/login", controllers.GoogleLogin)
	http.HandleFunc("/auth/google/callback", controllers.GoogleCallback)

	// --- (CRUD Produk dengan JWT Middleware) ---
	http.HandleFunc("/products/create", middleware.AuthMiddleware(controllers.CreateProduct))
	http.HandleFunc("/products/update", middleware.AuthMiddleware(controllers.UpdateProduct))
	http.HandleFunc("/products/delete", middleware.AuthMiddleware(controllers.DeleteProduct))
	http.HandleFunc("/products", middleware.AuthMiddleware(controllers.GetProducts))
	http.HandleFunc("/products/detail", middleware.AuthMiddleware(controllers.GetProductByID))

	port := ":9000"
	fmt.Printf("Server menyala dan mendengarkan pada port %s\n", port)

	// Materi 9 & 16: Menyalakan HTTP server dan menangani error jika gagal berjalan
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server gagal dijalankan: %v", err)
	}

}
