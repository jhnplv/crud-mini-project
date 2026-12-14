package main

import (
	"crud-mini-project/config"
	"crud-mini-project/controllers"
	_ "crud-mini-project/docs"
	"crud-mini-project/middleware"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// @title                       CRUD Mini Project API
// @version                     1.0
// @description                 REST API for user authentication (email/password and Google OAuth2) and product CRUD.
// @host                        localhost:9000
// @BasePath                    /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Enter the token as: Bearer {token}
func main() {
	// Memuat variabel lingkungan dari file .env
	godotenv.Load()

	// Menghubungkan ke database dan menjalankan auto-migration
	config.ConnectDB()

	// Materi 16: Mendaftarkan rute endpoint /healthcheck menggunakan http.HandleFunc
	//
	// Healthcheck godoc
	// @Summary      Health check
	// @Description  Reports that the server is running.
	// @Tags         health
	// @Produce      json
	// @Success      200  {object}  map[string]interface{}  "Keys: status, message"
	// @Router       /healthcheck [get]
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
	http.HandleFunc("/products/update/", middleware.AuthMiddleware(controllers.UpdateProduct))
	http.HandleFunc("/products/delete/", middleware.AuthMiddleware(controllers.DeleteProduct))
	http.HandleFunc("/products", middleware.AuthMiddleware(controllers.GetProducts))
	http.HandleFunc("/products/detail", middleware.AuthMiddleware(controllers.GetProductByID))

	// Swagger UI: http://localhost:9000/swagger/index.html
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	port := ":9000"
	fmt.Printf("Server menyala dan mendengarkan pada port %s\n", port)

	// Materi 9 & 16: Menyalakan HTTP server dan menangani error jika gagal berjalan
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server gagal dijalankan: %v", err)
	}

}
