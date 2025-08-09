package services

import (
	"dropbox/database"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"time"
)

func TokenCheck(c *fiber.Ctx) error {
	tokenStr := c.Cookies("jwt-cookie")
	if tokenStr == "" {
		return c.JSON(fiber.Map{
			"error": "you have no permission to use this service.",
		})
	}

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	})
	if err != nil {
		return err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return c.JSON(fiber.Map{
			"error": "you have no permission to use this service.",
		})
	}

	c.Locals("username", claims["username"].(string))

	return c.Next()
}

func RateLimiter(c *fiber.Ctx) error {
	key := "count" + c.IP()
	count, err := database.Redis.Incr(database.Ctx, key).Result()
	if err != nil {
		return c.JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if count == 1 {
		database.Redis.Expire(database.Ctx, key, time.Minute)
	}

	if count > 60 {
		return c.Status(429).JSON(fiber.Map{
			"error": "too many requests. please try later.",
		})
	}

	return c.Next()
}
