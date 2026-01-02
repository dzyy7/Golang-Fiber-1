package controllers

import (
	"latihan-fiber-gemini/config"
	"latihan-fiber-gemini/models"

	"github.com/gofiber/fiber/v2"
)

func GetAllBuku(c *fiber.Ctx) error {
	 var books []models.Buku
    result := config.DB.Find(&books)
    if result.Error != nil {
        return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
    }
    return c.JSON(books)
}

func GetJudulBuku(c *fiber.Ctx)error{
	judulCari := c.Params("judul")
	var buku models.Buku
	result := config.DB.Where("LOWER(judul) = LOWER(?)",judulCari).First(&buku)
	if result.Error != nil{
		return c.Status(404).JSON(fiber.Map{"Message": "Buku tidak ditemukan"})
	}
	return c.JSON(buku)
}

func PinjamBuku(c *fiber.Ctx)error{
	judulCari := c.Params("judul")
		var buku models.Buku

		if err:= config.DB.Where("LOWER(judul) = LOWER(?)",judulCari).First(&buku).Error;err!=nil{
			return c.Status(404).JSON(fiber.Map{"Message": "Buku tidak tersedia"})
		}
		if !buku.IsAvailable{
			return c.Status(400).JSON(fiber.Map{"Message":"Buku Sudah di pinjam"})
		}
		config.DB.Model(&buku).Update("IsAvailable",false)
		return c.JSON(fiber.Map{"Message":"Buku Berhasil di pinjam"})	
}

func KembalikanBuku(c *fiber.Ctx)error{
	judulCari := c.Params("judul")
		var buku models.Buku

		if err:= config.DB.Where("LOWER(judul) = LOWER(?)",judulCari).First(&buku).Error;err!=nil{
			return c.Status(404).JSON(fiber.Map{"Message": "Buku tidak tersedia"})
		}
		if buku.IsAvailable{
			return c.Status(400).JSON(fiber.Map{"Message":"Buku Tersedia"})
		}
		config.DB.Model(&buku).Update("IsAvailable",true)
		return c.JSON(fiber.Map{"Message":"Buku Berhasil di kembalikan"})	
}

func CreateBuku(c *fiber.Ctx)error{
	bukuBaru := new(models.Buku)
		if err := c.BodyParser(bukuBaru); err != nil{
			return c.Status(400).JSON(fiber.Map{"Message":"Format data salah atau JSON tidak valid"})
		}
		if bukuBaru.Judul == ""{
			return c.Status(400).JSON(fiber.Map{"Message":"Mohon Judul di isi"})
		}
		bukuBaru.IsAvailable = true
		config.DB.Create(&bukuBaru)
		return c.JSON(bukuBaru)
}

func DeleteBuku(c *fiber.Ctx)error{
	judulCari := c.Params("judul")
		result := config.DB.Where("LOWER(judul) = LOWER(?)", judulCari).Delete(&models.Buku{})
		if result.RowsAffected == 0{
			return c.Status(404).JSON(fiber.Map{"Message":"Buku Tidak Tersedia"})
		}
		return c.JSON(fiber.Map{"Message":"Buku berhasil di hapus"})
}