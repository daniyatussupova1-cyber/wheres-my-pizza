package main

import (
	"fmt"
	"os"

	"kitchen-service/internal/config"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	cfg := config.MustLoad(configPath)
	fmt.Println(cfg)

	// TODO: setup logger

	// TODO: init storage

	// TODO: connect to rabbitMq
}
