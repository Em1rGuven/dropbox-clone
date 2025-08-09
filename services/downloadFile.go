package services

import (
	"dropbox/database"
	"github.com/gofiber/fiber/v2"
)

func DownloadFile(c *fiber.Ctx) error {
	fileLink := c.Query("file")
	if fileLink == "" {
		return c.Status(404).JSON(fiber.Map{
			"error": "cannot find file. please try something else.",
		})
	}

	fileName := database.GetFileName(fileLink)
	if fileName == "" {
		return c.Status(404).JSON(fiber.Map{
			"error": "cannot find file. please try something else.",
		})
	}

	return c.Download("files/"+fileName, fileName)
}
