package controllers

import (
	"project-management/config"
	"project-management/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func CreateCard(c *fiber.Ctx) error {
	userIDstr := c.Locals("user_id").(string)
	userID, _ := uuid.Parse(userIDstr)

	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		ListID      string `json:"list_id"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Input data tidak valid",
		})
	}

	listID, _ := uuid.Parse(input.ListID)

	// Validasi: Apakah List ini ada di dalam Project yang dimiliki oleh User ini?
	var list models.List
	if err := config.DB.Joins("JOIN projects ON projects.id = lists.project_id").Where("lists.id = ? AND projects.user_id = ?", listID, userID).First(&list).Error; err != nil {
		return c.Status(403).JSON(fiber.Map{
			"message": "Akses ditolak atau list tidak di temukan",
		})
	}

	card := models.Card{
		Title:       input.Title,
		Description: input.Description,
		ListID:      listID,
	}

	config.DB.Create(&card)
	return c.Status(201).JSON(fiber.Map{
		"message": "Berhasil membuat card",
		"card":    card,
	})
}

func GetMyCard(c *fiber.Ctx) error {
	userIDstr := c.Locals("user_id").(string)

	userID, _ := uuid.Parse(userIDstr)

	var cards []models.Card
	if err := config.DB.Joins("JOIN lists ON lists.id = cards.list_id").Joins("JOIN projects ON projects.id = lists.project_id").Where("projects.user_id = ?", userID).Find(&cards).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Gagal mengambil data card",
		})
	}

	return c.JSON(cards)
}
