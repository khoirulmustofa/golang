// Package main menandakan bahwa ini adalah program utama (bukan library)
package main

// Import package gin dari library "github.com/gin-gonic/gin"
// Gin adalah framework web yang ringan dan cepat untuk Go
import "github.com/gin-gonic/gin"

// Fungsi utama (main) — titik awal eksekusi program
func main() {
	// Membuat instance router/gin dengan konfigurasi default
	// Konfigurasi default termasuk middleware logger dan recovery
	app := gin.Default()

	// Menentukan route HTTP GET untuk path "/ping"
	// Artinya, ketika ada permintaan HTTP GET ke /ping, maka fungsi anonymous ini akan dijalankan
	app.GET("/ping", func(context *gin.Context) {
		// Deklarasi variabel boolean bernama isValid, dan nilainya false
		isValid := false

		// Jika nilai isValid adalah false (kondisi if terpenuhi)
		if(!isValid) { // !isValid artinya "jika isValid adalah false"
			// Menghentikan eksekusi handler dan langsung mengembalikan response JSON dengan status 400 (Bad Request)
			context.AbortWithStatusJSON(400, gin.H{
				"error": "invalid request",
			})
			// Menghentikan eksekusi fungsi agar tidak lanjut ke response "pong"
			return
		}
		
		// Jika isValid adalah true, maka response JSON ini akan dikirim
		context.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// Kode di atas hanya mendefinisikan route, tapi tidak menjalankan server
	// Jika ingin server berjalan, tambahkan baris berikut:
	app.Run(":9000") // Secara default akan berjalan di localhost:8080
}