package main

import (
	"auth_service/internal/config"
	"fmt"
	"log"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using system env")
	}

	cfg := config.LoadConfig()
	fmt.Println(cfg)
}
