package database

import (
	"database/sql"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"log"
)

func IsExist(username string) bool {
	var exists int
	err := DB.QueryRow("SELECT 1 FROM users WHERE username = ? LIMIT 1", username).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false
		}
		log.Println("database error:", err)
		return false
	}
	return true
}

func CheckPassword(username, password string) bool {
	var storedHash string
	err := DB.QueryRow("SELECT passwordHash FROM users WHERE username = ? LIMIT 1", username).Scan(&storedHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false
		}
		log.Println("database error:", err)
		return false
	}
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	return err == nil
}

func AddUser(username string, hashedPassword string) error {
	_, err := DB.Exec("INSERT INTO users (username, passwordHash) VALUES (?, ?)", username, hashedPassword)
	return err
}

func GetUserID(username string) int {
	var id int
	if err := DB.QueryRow("SELECT id FROM users WHERE username = ? limit 1", username).Scan(&id); err != nil {
		log.Println("database error:", err)
	}
	return id
}

func AddFileToDB(username, fileName, fileLink string, size int) error {
	userID := GetUserID(username)
	size /= 1024 * 1024
	_, err := DB.Exec("INSERT INTO files (userID, fileName, fileLink, size) VALUES (?, ?, ?, ?)", userID, fileName, fileLink, size)
	return err
}

func GetFileName(fileLink string) string {
	var fileName string
	if err := DB.QueryRow("SELECT  fileName FROM files WHERE fileLink = ?", fileLink).Scan(&fileName); err != nil {
		log.Println("database error:", err)
	}
	return fileName
}
