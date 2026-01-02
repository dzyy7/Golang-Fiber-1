package main

import (
	"latihan-fiber-gemini/config"
	"latihan-fiber-gemini/controllers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	config.ConnectDB()
    app := fiber.New()


	//API Get buku
	app.Get("/buku",controllers.GetAllBuku)

	//API Get Judul Buku
	app.Get("/buku/:judul", controllers.GetJudulBuku)

	//API Pinjam&mengembalikan Buku
	app.Patch("/buku/:judul/pinjam", controllers.PinjamBuku)
	app.Patch("/buku/:judul/kembalikan", controllers.KembalikanBuku)

	//API Post Buku
	app.Post("/buku", controllers.CreateBuku)

	//API Delete Buku
	app.Delete("/buku/:judul", controllers.DeleteBuku)

    // Menjalankan server di port 3000
    app.Listen(":3000")
}