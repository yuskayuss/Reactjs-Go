package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// --- Structs untuk Model Data ---
type User struct {
	gorm.Model
	Username     string `json:"username" gorm:"unique"`
	PasswordHash string `json:"-"`
	RoleID       uint
	Role         Role `json:"role"`
}

type Role struct {
	gorm.Model
	Name string `json:"name" gorm:"unique"`
}

// Struct untuk permintaan login
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Struct untuk respons login
type LoginResponse struct {
	Token  string `json:"token"`
	Role   string `json:"role"`
	UserID uint   `json:"user_id"`
}

// Struct untuk respons error yang konsisten
type APIError struct {
	Message string `json:"message"`
}

// Struct untuk claim JWT
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

var db *gorm.DB
var jwtSecret []byte

func main() {
	// Ganti dengan DSN database PostgreSQL Anda
	dsn := "host=localhost user=postgres password=Jambu dbname=db_operasional port=5432 sslmode=disable TimeZone=Asia/Jakarta"
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	// Lakukan migrasi skema database (untuk User dan Role)
	db.AutoMigrate(&User{}, &Role{})

	// Panggil fungsi untuk menambahkan data awal (seeding)
	seedInitialData(db)

	// Atur secret key untuk JWT
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		jwtSecret = []byte("super-secret-key-yang-sangat-rahasia") // Secret default jika tidak ada env
		log.Println("Menggunakan secret key default. Harap atur variabel lingkungan JWT_SECRET di produksi.")
	}

	// Buat router Gorilla Mux
	router := mux.NewRouter()

	// Konfigurasi CORS dengan paket 'rs/cors'
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // Mengizinkan semua origin
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
		ExposedHeaders: []string{"Content-Length"},
		AllowCredentials: true,
	})

	// Terapkan middleware CORS ke semua permintaan yang masuk
	handler := c.Handler(router)

	// Endpoint publik
	router.HandleFunc("/api/login", loginHandler).Methods("POST")

	// Endpoint yang dilindungi dengan middleware otentikasi
	router.Handle("/api/reports/finance", roleMiddleware([]string{"admin", "staff_finance"}, http.HandlerFunc(financeReportHandler))).Methods("GET")
	router.Handle("/api/reports/penjualan", roleMiddleware([]string{"admin", "staff_penjualan"}, http.HandlerFunc(salesReportHandler))).Methods("GET")
	router.Handle("/api/inventory", roleMiddleware([]string{"admin", "staff_gudang"}, http.HandlerFunc(warehouseHandler))).Methods("GET")
	router.Handle("/api/purchasing/orders", roleMiddleware([]string{"admin", "staff_purchasing"}, http.HandlerFunc(purchasingHandler))).Methods("POST")
	router.Handle("/api/dashboard/admin", roleMiddleware([]string{"admin"}, http.HandlerFunc(adminDashboardHandler))).Methods("GET")

	fmt.Println("Server berjalan di port :8081")
	log.Fatal(http.ListenAndServe(":8081", handler)) // Jalankan server dengan handler yang sudah di-wrap oleh CORS
}

// --- Fungsi untuk Seeding Data Awal ---
func seedInitialData(db *gorm.DB) {
	roles := []string{"admin", "staff_finance", "staff_penjualan", "staff_gudang", "staff_purchasing"}
	
	// Tambahkan semua peran jika belum ada
	for _, roleName := range roles {
		var role Role
		if db.Where("name = ?", roleName).First(&role).Error != nil {
			newRole := Role{Name: roleName}
			db.Create(&newRole)
			log.Printf("Peran '%s' berhasil ditambahkan.\n", roleName)
		}
	}

	// Tambahkan pengguna untuk setiap peran jika belum ada
	for _, roleName := range roles {
		var user User
		if db.Where("username = ?", roleName).First(&user).Error != nil {
			var role Role
			db.Where("name = ?", roleName).First(&role)

			password := roleName // Password sama dengan nama peran
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				log.Fatalf("Gagal membuat hash password untuk %s: %v", roleName, err)
			}

			newUser := User{
				Username:     roleName,
				PasswordHash: string(hashedPassword),
				RoleID:       role.ID,
			}
			db.Create(&newUser)
			log.Printf("Pengguna '%s' dengan password '%s' berhasil ditambahkan.\n", roleName, password)
		}
	}
}

// --- Fungsi Helper untuk Mengirim Respons JSON Error ---
func sendJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIError{Message: message})
}

// --- Handler API ---
func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSONError(w, "Payload JSON tidak valid", http.StatusBadRequest)
		return
	}

	var user User
	if err := db.Where("username = ?", req.Username).Preload("Role").First(&user).Error; err != nil {
		sendJSONError(w, "Username atau password salah", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		sendJSONError(w, "Username atau password salah", http.StatusUnauthorized)
		return
	}

	expirationTime := time.Now().Add(5 * time.Hour)
	claims := &Claims{
		UserID: user.ID,
		Role:   user.Role.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		sendJSONError(w, "Gagal membuat token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LoginResponse{
		Token:  tokenString,
		Role:   user.Role.Name,
		UserID: user.ID,
	})
}

// --- Middleware untuk Otorisasi Berdasarkan Peran ---
func roleMiddleware(allowedRoles []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			sendJSONError(w, "Header otorisasi diperlukan", http.StatusUnauthorized)
			return
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			sendJSONError(w, "Token tidak valid", http.StatusUnauthorized)
			return
		}

		isAllowed := false
		for _, role := range allowedRoles {
			if claims.Role == role {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			sendJSONError(w, "Akses ditolak: Peran tidak diizinkan", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// --- Endpoint yang Dilindungi ---
func financeReportHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Ini adalah laporan keuangan. Hanya admin dan staff finance yang bisa melihat.",
		"data":    "Laporan laba rugi Q3 2024...",
	})
}

func salesReportHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Ini adalah laporan penjualan. Hanya admin dan staff penjualan yang bisa melihat.",
		"data":    "Total penjualan bulan ini: Rp 125,000,000",
	})
}

func warehouseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Ini adalah data stok gudang. Hanya admin dan staff gudang yang bisa melihat.",
		"data":    "Daftar stok barang...",
	})
}

func purchasingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Ini adalah endpoint untuk membuat pesanan pembelian. Hanya admin dan staff purchasing yang bisa mengakses.",
		"data":    "Pesanan baru dibuat untuk supplier X.",
	})
}

func adminDashboardHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Ini adalah dashboard admin. Hanya admin yang bisa melihat.",
		"data":    "Selamat datang, Admin!",
	})
}
