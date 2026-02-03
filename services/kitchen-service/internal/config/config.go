package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Env            string `yaml:"env"`
	PostgresConfig `yaml:"database"`
	RabbitMQ       `yaml:"rabbitmq"`
}

type PostgresConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Db       string `yaml:"database"`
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
		log.Fatal("Load config file error: ", err)
		return nil
	}

	var cfg Config

	if err = yaml.Unmarshal(file, &cfg); err != nil {
		log.Fatal("Unmarshal config error: ", err)
		return nil
	}
	return &cfg
}
