package main

import (
	"log"

	"backend/controllers"
	"backend/database"
	"backend/middleware"
	"backend/models"

	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Koneksi ke Database
	database.Connect()

	// Migrasi otomatis untuk memastikan tabel ada
	database.DB.AutoMigrate(&models.Material{}, &models.User{}, &models.BlacklistedToken{}, &models.Image{})

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://192.168.18.2:5173"}, // Alamat Svelte Anda
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"}, // <-- Ini kunci penyelesaiannya!
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Static("/uploads", "./uploads")

	// Endpoint untuk upload file

	r.POST("/api/auth/register", controllers.Register)
	r.POST("/api/auth/login", controllers.Login)

	r.GET("/api/materi", controllers.GetMateriAll)    // Menampilkan list di Home
	r.GET("/api/materi/:slug", controllers.GetMateri) // Menampilkan halaman detail materi

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{

		protected.POST("/api/materi", controllers.CreateMaterial)
		protected.PUT("/api/materi/:slug", controllers.UpdateMaterial)
		protected.DELETE("/api/materi/:slug", controllers.DeleteMaterial)
		protected.POST("/api/logout", controllers.LogoutUser)

		protected.POST("/api/upload", controllers.UploadImage)
		protected.GET("/api/images", controllers.GetImages)
		protected.DELETE("/api/images/:id", controllers.DeleteImage)

		// Pastikan dibungkus dengan middleware admin
		protected.GET("/api/trash/materi", controllers.GetTrashedMaterials)
		protected.PUT("/api/trash/materi/:slug/restore", controllers.RestoreMaterial)
		protected.DELETE("/api/trash/materi/:slug/force", controllers.ForceDeleteMaterial)
	}

	log.Println("Server berjalan di port 8080...")
	r.Run(":8080")
}
