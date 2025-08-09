package services

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"time"
)

func CreateToken(username string, c *fiber.Ctx) error {
	claims := jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(3 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return err
	}

	CreateCookie(tokenString, c)

	return nil
}

func CreateCookie(tokenString string, c *fiber.Ctx) {
	loginCookie := new(fiber.Cookie)
	loginCookie.Name = "jwt-cookie"
	loginCookie.Value = tokenString
	loginCookie.Path = "/"
	loginCookie.Secure = false
	loginCookie.HTTPOnly = true
	loginCookie.Expires = time.Now().Add(3 * time.Hour)
	loginCookie.SameSite = "Lax"
	c.Cookie(loginCookie)
}

func TokenParse() {

}
