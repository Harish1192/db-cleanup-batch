package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	BatchSize   int
	CleanStatus string
	SleepMS     int
}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}
	//batchSize and sleepTime are expected to be integers, so we need to convert them from string
	batchSize, err := strconv.Atoi(os.Getenv("BATCH_SIZE"))
	if err != nil {
		return nil, fmt.Errorf("error fetching BATCH_SIZE: %w", err)
	}

	sleepTime, err := strconv.Atoi(os.Getenv("SLEEP_MS"))
	if err != nil {
		return nil, fmt.Errorf("error fetching SLEEP_MS: %w", err)
	}
	//&Config means we are returning a pointer to the Config struct, which is more efficient than returning a copy of the struct
	return &Config{
		DBHost:      os.Getenv("DB_HOST"),
		DBPort:      os.Getenv("DB_PORT"),
		DBUser:      os.Getenv("DB_USER"),
		DBPassword:  os.Getenv("DB_PASSWORD"),
		DBName:      os.Getenv("DB_NAME"),
		BatchSize:   batchSize,
		CleanStatus: os.Getenv("CLEAN_STATUS"),
		SleepMS:     sleepTime,
	}, nil
}
