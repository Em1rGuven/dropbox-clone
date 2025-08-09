package services

import (
	"dropbox/database"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxUploadSize = 5 // MB
	chars         = "qwertyuopasdfghjklimnbvcxz1234567890"
	timeFormat    = "2006-01-02_15-04-05.000"
)

func RandText() string {
	text := ""
	for range 7 {
		text += string(chars[rand.Intn(len(chars))])
	}
	return text
}

func UploadFile(c *fiber.Ctx) error {
	_ = os.MkdirAll("files", os.ModePerm)
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	fmt.Println("UploadFile")
	ext := filepath.Ext(file.Filename) // .txt, .jpg, .mp4...
	safeName := file.Filename
	safeName = strings.TrimSuffix(safeName, ext)
	safeName += time.Now().Format(timeFormat) + "_" + RandText() + ext

	size := float64(file.Size) / (1024 * 1024)
	if size > maxUploadSize {
		return c.JSON(fiber.Map{
			"error": "cannot upload the file. the size is too big.",
		})
	}

	if err := c.SaveFile(file, "files/"+safeName); err != nil {
		return c.JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	linkExt := CreateFileLink(safeName)
	fileLink := os.Getenv("HOST") + "/download?file=" + linkExt

	if err := database.AddFileToDB(c.Locals("username").(string), safeName, linkExt, int(file.Size)); err != nil {
		_ = os.Remove("files/" + safeName)
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if err := WriteLogs("upload", c.Locals("username").(string)); err != nil {
		log.Println(err.Error())
	}

	return c.JSON(fiber.Map{
		"message":   "file upload successfully",
		"file link": fileLink,
	})
}
