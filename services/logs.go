package services

import (
	"fmt"
	"log"
	"os"
	"time"
)

var (
	logTypes = map[string]string{
		"register": "user registered",
		"login":    "user login",
		"upload":   "user upload",
		"download": "user download",
	}
	logName = ".log"
)

func WriteLogs(kind, username string) error {
	if _, ok := logTypes[kind]; !ok {
		log.Println("unknown log type : ", kind)
		return fmt.Errorf("unknown log type : %s", kind)
	}

	file, err := os.OpenFile(logName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Println(err)
		return err
	}
	defer file.Close()

	var text string
	if kind == "download" {
		text = "[" + time.Now().Format("2006-01-02 15:04:05") + "] " + logTypes[kind] + "\n"
	} else {
		text = "[" + time.Now().Format("2006-01-02 15:04:05") + "] " + username + " " + logTypes[kind] + "\n"
	}

	_, err = file.WriteString(text)
	if err != nil {
		log.Println(err)
		return err
	}
	return nil
}

func ResetLogs() {
	for {
		var err error
		if err = os.Remove(logName); err != nil {
			log.Println(err)
		}

		if _, err = os.Create(logName); err != nil {
			log.Println(err)
		}
		time.Sleep(time.Hour * 72)
	}
}
