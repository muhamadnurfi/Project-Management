package controllers

import (
	"project-management/config"
	"project-management/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func CreateProject(c *fiber.Ctx) error {
	// ambil ID user dari locals yang diisi oleh middleware
	userIDStr := c.Locals("user_id").(string)

	// konversi string ke tipe uuid.UUID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Format ID user tidak valid",
		})
	}

	// tangkap input dari user
	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Input data tidak valid",
		})
	}

	// buat objek project
	project := models.Project{
		Name:        input.Name,
		Description: input.Description,
		UserID:      userID,
	}

	// simpan ke database
	result := config.DB.Create(&project)
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Gagal membuat project",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Berhasil menambahkan project",
		"project": project,
	})
}

func GetMyProject(c *fiber.Ctx) error {
	userIDstr := c.Locals("user_id").(string)

	userID, _ := uuid.Parse(userIDstr)

	var projects []models.Project

	// Cari semua project yang UserID-nya sama dengan ID si pengirim request
	config.DB.Where("user_id = ?", userID).Find(&projects)

	return c.JSON(projects)
}
