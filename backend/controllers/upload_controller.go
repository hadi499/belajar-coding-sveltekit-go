package controllers

import (
	"backend/database" // Sesuaikan path ini
	"backend/models"   // Sesuaikan path ini
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// 1. UPDATE: Fungsi Upload Gambar
func UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak ada gambar yang diunggah"})
		return
	}

	waktuSekarang := time.Now().Unix()
	namaFileAsli := filepath.Base(file.Filename)
	namaFileUnik := fmt.Sprintf("%d_%s", waktuSekarang, namaFileAsli)

	pathSimpan := filepath.Join("uploads", namaFileUnik)

	if err := c.SaveUploadedFile(file, pathSimpan); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan gambar secara fisik"})
		return
	}

	urlGambar := fmt.Sprintf("http://localhost:8080/uploads/%s", namaFileUnik)

	// --- BAGIAN BARU: Simpan ke Database ---
	gambarBaru := models.Image{
		NamaFile: namaFileUnik,
		URL:      urlGambar,
	}

	if err := database.DB.Create(&gambarBaru).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data gambar ke database"})
		return
	}
	// ---------------------------------------

	c.JSON(http.StatusOK, gin.H{
		"message": "Gambar berhasil diunggah!",
		"data":    gambarBaru, // Mengirim objek lengkap ke frontend
	})
}

// 2. BARU: Fungsi untuk mengambil semua gambar
func GetImages(c *gin.Context) {
	var daftarGambar []models.Image

	// Ambil semua gambar, urutkan dari yang paling baru diupload
	if err := database.DB.Order("created_at desc").Find(&daftarGambar).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar gambar"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil galeri",
		"data":    daftarGambar,
	})
}

// Fungsi DeleteImage
func DeleteImage(c *gin.Context) {
	idParam := c.Param("id") // Kita gunakan ID untuk mencari gambarnya
	var image models.Image

	// 1. Cari data gambar di database berdasarkan ID
	if err := database.DB.First(&image, idParam).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gambar tidak ditemukan di database"})
		return
	}

	// 2. Hapus file fisik dari folder 'uploads'
	pathFile := filepath.Join("uploads", image.NamaFile)
	err := os.Remove(pathFile)

	// Cek error: Jika error terjadi dan BUKAN karena file tidak ada (IsNotExist), hentikan proses
	if err != nil && !os.IsNotExist(err) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus file fisik di server"})
		return
	}

	// 3. Hapus data dari database PostgreSQL
	// Menggunakan Unscoped() agar data benar-benar terhapus (bukan soft delete)
	if err := database.DB.Unscoped().Delete(&image).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data dari database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Gambar beserta file fisiknya berhasil dihapus!"})
}
