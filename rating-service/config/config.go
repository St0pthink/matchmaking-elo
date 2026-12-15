package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Server                ServerConfig          `yaml:"server"`
	Database              DatabaseConfig        `yaml:"database"`
	Redis                 RedisConfig           `yaml:"redis"`
	Kafka                 KafkaConfig           `yaml:"kafka"`
	RatingServiceSettings RatingServiceSettings `yaml:"RatingServiceSettings"`
}

type ServerConfig struct {
	GRPCAddr string `yaml:"grpc_addr"`
	HTTPAddr string `yaml:"http_addr"`
}

type DatabaseConfig struct {
	Username string        `yaml:"username"`
	Password string        `yaml:"password"`
	DBName   string        `yaml:"name"`
	Shards   []ShardConfig `yaml:"shards"`
}

type ShardConfig struct {
	Host    string `yaml:"host"`
	Port    int    `yaml:"port"`
	Buckets []int  `yaml:"buckets"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type KafkaConfig struct {
	Host                   string        `yaml:"host"`
	Port                   int           `yaml:"port"`
	MatchFinishedTopicName string        `yaml:"match_finished_topic_name"`
	BatchSize              int           `yaml:"batch_size"`
	BatchTimeout           time.Duration `yaml:"batch_timeout"`
}

type RatingServiceSettings struct {
	MinNicknameLen  int `yaml:"minNicknameLen"`
	MaxNicknameLen  int `yaml:"maxNicknameLen"`
	StartRating     int `yaml:"startRating"`
	LeaderboardSize int `yaml:"leaderboardSize"`
	KFactor         int `yaml:"kFactor"`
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
