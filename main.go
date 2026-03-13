package main

import (
	"db-cleanup-batch/cleaner"
	"db-cleanup-batch/config"
	"db-cleanup-batch/db"
	"db-cleanup-batch/logger"
	"os"
)

func main() {
	//Init logger first to capture all logs, including those from config loading and DB connection
	if err := logger.InitLogger(); err != nil {
		os.Exit(1)
	}
	logger.Log.Println("Starting batch process...")

	//Loading config
	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Log.Printf("Error loading config: %v", err)
		os.Exit(1)
	}

	logger.Log.Println("Config loaded...")

	//Connecting to DB
	dbConn, err := db.Connect(cfg)
	if err != nil {
		logger.Log.Printf("Error connecting to DB: %v", err)
		os.Exit(1)
	}
	defer dbConn.Close()

	logger.Log.Println("DB Connected...")

	//Running cleaner
	result := cleaner.Run(dbConn, cfg)

	logger.Log.Printf("Batch completed. Total deleted: %d, Duration: %s, Errors: %v", result.Deleted, result.Dur, result.ErrFlag)

	if result.ErrFlag {
		os.Exit(1)
	}

	os.Exit(0)

}
