package controllers

import (
	"log"
	"project-management/config"
	"project-management/models"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var JWT_SECRET = "rahasia_super_aman"

func Login(c *fiber.Ctx) error {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Input data tidak valid",
		})
	}

	// cari user berdasarkan email
	var user models.User
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "User tidak ditemukan",
		})
	}

	// bandingkan passsword (input vs database)
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"message": "Password salah",
		})
	}

	// jika benar, buat token jwt
	claims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte(JWT_SECRET))
	if err != nil {
		log.Printf("Gagal saat membuat token: %v\n", err)
		return c.Status(500).JSON(fiber.Map{
			"message": "Gagal membuat token",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Login berhasil",
		"token":   t,
	})

}

func Register(c *fiber.Ctx) error {
	// Definisikan struct yang ingin dikirim user
	var input struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	// parsing json yang di input user
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Input data tidak valid",
		})
	}

	// hash passwordnya
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	// masukkan ke model GORM
	user := models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	// simpan ke database
	result := config.DB.Create(&user)
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Gagal membuat user baru",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Registrasi berhasil",
		"user":    user,
	})
}
