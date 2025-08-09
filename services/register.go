package services

import (
	"dropbox/database"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"log"
)

const (
	MinPasswordLength = 6
	MaxPasswordLength = 20
)

func Signup(c *fiber.Ctx) error {
	username := c.FormValue("username")
	password := c.FormValue("password")
	passwordCheck := c.FormValue("password_check")

	if password != passwordCheck {
		return c.JSON(fiber.Map{
			"error": "password does not match. please try again.",
		})
	}

	if username == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "username is required.",
		})
	} else if len(password) < MinPasswordLength || len(password) > MaxPasswordLength {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "password length must be between 6 and 20 characters.",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error. please try again.",
		})
	}

	if database.IsExist(username) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "this username is already taken.",
		})
	}

	if err := database.AddUser(username, string(hashedPassword)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error. please try again.",
		})
	}

	if err := CreateToken(username, c); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error. please try again.",
		})
	}

	if err := WriteLogs("register", username); err != nil {
		log.Println("cannot write into the .log file : ", err)
	}

	return c.JSON(fiber.Map{
		"message": "user created successfully.",
	})
}
