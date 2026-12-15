package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Kafka    KafkaConfig    `yaml:"kafka"`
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

type KafkaConfig struct {
	Host                   string        `yaml:"host"`
	Port                   int           `yaml:"port"`
	MatchCreatedTopicName  string        `yaml:"match_created_topic_name"`
	MatchFinishedTopicName string        `yaml:"match_finished_topic_name"`
	BatchSize              int           `yaml:"batch_size"`
	ConsumeBatchTimeout    time.Duration `yaml:"consume_batch_timeout"`
	ProduceBatchTimeout    time.Duration `yaml:"produce_batch_timeout"`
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
