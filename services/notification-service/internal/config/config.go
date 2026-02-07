package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Env string `yaml:"env"`

	RabbitMQ `yaml:"rabbitmq"`
}

type RabbitMQ struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	User string `yaml:"user"`
	Pass string `yaml:"password"`
}

func MustLoad(configPath string) *Config {
	file, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatal(err)
		return nil
	}

	var cfg Config

	err = yaml.Unmarshal(file, &cfg)
	if err != nil {
		log.Fatal(err)
		return nil
	}

	return &cfg
}
