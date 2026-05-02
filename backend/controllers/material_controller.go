package controllers

import (
	"backend/database"
	"backend/models"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gosimple/slug"
	"gorm.io/gorm"
)

func GetMateriAll(c *gin.Context) {
	var daftarMateri []models.Material

	// OPTIMASI: Gunakan .Select() agar GORM TIDAK memanggil kolom "kode_html".
	// Ini membuat pengiriman data ke SvelteKit jauh lebih ringan dan cepat!
	if err := database.DB.Select("id", "slug", "judul", "deskripsi", "created_at").Order("id asc").Find(&daftarMateri).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil daftar materi dari database",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil daftar materi",
		"data":    daftarMateri,
	})
}

// 2. GetMateri: Mengambil satu materi spesifik beserta Kode HTML-nya (Untuk Halaman Detail)
func GetMateri(c *gin.Context) {
	// Menangkap parameter "slug" dari URL (misal: /api/materi/kotak-ajaib)
	slugParam := c.Param("slug")

	var materi models.Material

	// Mencari data di database yang kolom slug-nya cocok dengan slugParam
	// Di sini kita tidak pakai .Select(), sehingga KodeHTML akan ikut terpanggil
	if err := database.DB.Where("slug = ?", slugParam).First(&materi).Error; err != nil {

		// Jika datanya tidak ditemukan (Materi belum dibuat / URL salah)
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Materi tidak ditemukan",
			})
			return
		}

		// Jika ada error lain pada database
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Terjadi kesalahan pada server",
		})
		return
	}

	// Jika berhasil ditemukan, kirim datanya
	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil materi",
		"data":    materi,
	})
}

// Contoh menggunakan Gin Framework
func CreateMaterial(c *gin.Context) {
	var input struct {
		Judul     string `json:"judul" binding:"required"`
		Deskripsi string `json:"deskripsi"`
		KodeHTML  string `json:"kode_html" binding:"required"`
	}

	// 1. Tangkap data dari SvelteKit
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 2. Buat Slug otomatis dari Judul (misal: "Kotak Ajaib" -> "kotak-ajaib")
	// Anda bisa menggunakan package pihak ketiga seperti github.com/gosimple/slug
	slugText := slug.Make(input.Judul)

	// 3. Masukkan ke dalam Struct GORM
	materiBaru := models.Material{
		Slug:      slugText,
		Judul:     input.Judul,
		Deskripsi: input.Deskripsi,
		KodeHTML:  input.KodeHTML,
	}

	// 4. Simpan ke PostgreSQL
	if err := database.DB.Create(&materiBaru).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal menyimpan materi ke database"})
		return
	}

	// 5. Berikan respon sukses ke frontend
	c.JSON(201, gin.H{
		"message": "Materi berhasil dibuat!",
		"data":    materiBaru,
	})
}

// 1. UpdateMaterial: Mengubah data materi yang sudah ada
func UpdateMaterial(c *gin.Context) {
	slugParam := c.Param("slug")
	var materi models.Material

	// Cari materi berdasarkan slug lama
	if err := database.DB.Where("slug = ?", slugParam).First(&materi).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Materi tidak ditemukan"})
		return
	}

	// Tangkap data baru dari frontend
	var input struct {
		Judul     string `json:"judul"`
		Deskripsi string `json:"deskripsi"`
		KodeHTML  string `json:"kode_html"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update data materi
	materi.Judul = input.Judul
	materi.Deskripsi = input.Deskripsi
	materi.KodeHTML = input.KodeHTML

	// Jika judul berubah, slug juga ikut berubah otomatis
	materi.Slug = slug.Make(input.Judul)

	if err := database.DB.Save(&materi).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui materi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Materi berhasil diperbarui", "data": materi})
}

// 2. DeleteMaterial: Menghapus materi dari database
func DeleteMaterial(c *gin.Context) {
	slugParam := c.Param("slug")

	// Eksekusi penghapusan (menggunakan Unscoped jika ingin benar-benar hilang dari DB)
	// Jika tidak pakai Unscoped, GORM hanya melakukan Soft Delete (mengisi deleted_at)
	result := database.DB.Where("slug = ?", slugParam).Delete(&models.Material{})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus materi"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Materi tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Materi berhasil dihapus"})
}

// 2. Lihat Isi Trash
func GetTrashedMaterials(c *gin.Context) {
	var trashedMaterials []models.Material

	// Gunakan Unscoped() lalu filter yang deleted_at-nya TIDAK NULL
	if err := database.DB.Unscoped().Where("deleted_at IS NOT NULL").Find(&trashedMaterials).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data trash"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": trashedMaterials})
}

// 3. Pulihkan dari Trash (Restore)
func RestoreMaterial(c *gin.Context) {
	slugParam := c.Param("slug")

	// Ubah deleted_at menjadi NULL agar data kembali normal
	if err := database.DB.Unscoped().Model(&models.Material{}).Where("slug = ?", slugParam).Update("deleted_at", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulihkan materi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Materi berhasil dipulihkan"})
}

// 4. Hapus Permanen dari Trash (Hard Delete)
func ForceDeleteMaterial(c *gin.Context) {
	slugParam := c.Param("slug")

	// Gunakan Unscoped() untuk menghapus data secara fisik dari PostgreSQL
	if err := database.DB.Unscoped().Where("slug = ?", slugParam).Delete(&models.Material{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus permanen"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Materi berhasil dihapus permanen"})
}
