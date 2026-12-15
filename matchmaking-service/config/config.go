package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Server              ServerConfig        `yaml:"server"`
	Redis               RedisConfig         `yaml:"redis"`
	Kafka               KafkaConfig         `yaml:"kafka"`
	Clients             ClientsConfig       `yaml:"clients"`
	MatchmakingSettings MatchmakingSettings `yaml:"MatchmakingSettings"`
}

type ServerConfig struct {
	GRPCAddr string `yaml:"grpc_addr"`
	HTTPAddr string `yaml:"http_addr"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type KafkaConfig struct {
	Host                  string        `yaml:"host"`
	Port                  int           `yaml:"port"`
	MatchCreatedTopicName string        `yaml:"match_created_topic_name"`
	BatchSize             int           `yaml:"batch_size"`
	BatchTimeout          time.Duration `yaml:"batch_timeout"`
}

type ClientsConfig struct {
	MatchAddr  string `yaml:"match_addr"`
	RatingAddr string `yaml:"rating_addr"`
}

type MatchmakingSettings struct {
	FindInterval time.Duration `yaml:"findInterval"`
	BaseDiff     int           `yaml:"baseDiff"`
	DiffStep     int           `yaml:"diffStep"`
	StepTime     time.Duration `yaml:"stepTime"`
	MaxWait      time.Duration `yaml:"maxWait"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &config, nil
}
