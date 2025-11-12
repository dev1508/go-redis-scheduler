package utils

import (
	"log"
	"os"
)

func SetupLogger() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetOutput(os.Stdout)
}

func LogInfo(message string, args ...interface{}) {
	log.Printf("[INFO] "+message, args...)
}

func LogError(message string, args ...interface{}) {
	log.Printf("[ERROR] "+message, args...)
}

func LogWarn(message string, args ...interface{}) {
	log.Printf("[WARN] "+message, args...)
}
