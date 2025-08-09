package services

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/gofiber/fiber/v2"
)

func Welcome(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "welcome to the dropbox clone! please sign in or sign up to use this service.",
	})
}

func Logout(c *fiber.Ctx) error {
	logoutCookie := new(fiber.Cookie)
	logoutCookie.Name = "jwt-cookie"
	logoutCookie.Value = ""
	logoutCookie.Path = "/"
	logoutCookie.MaxAge = -1
	logoutCookie.HTTPOnly = true
	c.Cookie(logoutCookie)

	return c.JSON(fiber.Map{
		"message": "logout successfully",
	})
}

func CreateFileLink(fileName string) string {
	hash := sha256.Sum256([]byte(fileName))
	return hex.EncodeToString(hash[:12])
}
