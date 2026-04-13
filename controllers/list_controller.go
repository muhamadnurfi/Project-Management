package controllers

import (
	"project-management/config"
	"project-management/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func CreateList(c *fiber.Ctx) error {
	userIDstr := c.Locals("user_id").(string)
	userID, _ := uuid.Parse(userIDstr)

	var input struct {
		Name      string `json:"name"`
		ProjectID string `json:"project_id"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Input data tidak valid",
		})
	}

	projectID, err := uuid.Parse(input.ProjectID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "ID project tidak valid",
		})
	}

	// cek project ini benar-benar milik user yang sedang login
	var projects models.Project
	if err := config.DB.Where("id = ? AND user_id = ?", projectID, userID).First(&projects).Error; err != nil {
		return c.Status(403).JSON(fiber.Map{
			"message": "Anda tidak memiliki akses ke project ini",
		})
	}

	// buat objek list
	list := models.List{
		Name:      input.Name,
		ProjectID: projectID,
	}

	config.DB.Create(&list)

	return c.Status(201).JSON(fiber.Map{
		"message": "Berhasil membuat list baru",
		"list":    list,
	})

}

func GetMyList(c *fiber.Ctx) error {
	userIDstr := c.Locals("user_id").(string)

	userID, _ := uuid.Parse(userIDstr)

	var lists []models.List
	err := config.DB.Joins("JOIN projects ON projects.id = lists.project_id").Where("projects.user_id = ?", userID).Find(&lists).Error
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Gagal mengambil data list",
		})
	}

	return c.JSON(lists)
}
