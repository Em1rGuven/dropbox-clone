package services

import (
	"dropbox/database"
	"github.com/gofiber/fiber/v2"
	"log"
)

func Login(c *fiber.Ctx) error {
	username := c.FormValue("username")
	password := c.FormValue("password")

	if !database.IsExist(username) || !database.CheckPassword(username, password) {
		return c.Status(401).JSON(fiber.Map{
			"message": "wrong username or password. please try again.",
		})
	}

	if err := CreateToken(username, c); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if err := WriteLogs("login", username); err != nil {
		log.Println(err.Error())
	}

	return c.JSON(fiber.Map{
		"message": "login successfully",
	})
}
