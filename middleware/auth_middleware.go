package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

var JWT_SECRET = "rahasia_super_aman"

func Auth(c *fiber.Ctx) error {
	// ambil token dari header "Authorization"
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(401).JSON(fiber.Map{
			"message": "Anda harus login terlebih dahulu",
		})
	}

	// potong kata "Bearer" untuk mengambil tokennya aja
	tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

	// validasi token
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(JWT_SECRET), nil
	})
	if err != nil || !token.Valid {
		return c.Status(401).JSON(fiber.Map{
			"message": "Token tidak valid",
		})
	}

	// simpan data user dari token kedalam context
	claims := token.Claims.(jwt.MapClaims)

	// UUID di JWT akan berbentuk string
	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"message": "Format user ID salah",
		})
	}

	// Simpan ke locals
	c.Locals("user_id", userIDStr)

	return c.Next()
}
