package config

import (
	"log"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Env            string `yaml:"env"`
	PostgresConfig `yaml:"database"`
	RabbitMQ       `yaml:"rabbitmq"`
	Server         `yaml:"http"`
}

type PostgresConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	User string `yaml:"user"`
	Pass string `yaml:"password"`
	DB   string `yaml:"database"`
}

type RabbitMQ struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	User string `yaml:"user"`
	Pass string `yaml:"password"`
}

type Server struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	IdleTimeout  time.Duration `yaml:"idleTimeout"`
	ReadTimeout  time.Duration `yaml:"readTimeout"`
	WriteTimeout time.Duration `yaml:"writeTimeout"`
}

func LoadConfig(configPath string) *Config {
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
