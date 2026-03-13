package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

var Log *log.Logger

func InitLogger() error {
	err := os.MkdirAll("batchlogs", 0755)
	if err != nil {
		return fmt.Errorf("Error creating log dir :%w", err)
	}

	fileName := fmt.Sprintf("batchlogs/batch_%s.log", time.Now().Format("2006-01-02"))
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	//File open flags meaning append to file if exists, create if it doesnt and open for writing only
	if err != nil {
		return fmt.Errorf("Issue while opening log files: %w", err)
	}

	multi := io.MultiWriter(os.Stdout, file)
	Log = log.New(multi, "[CleanUpBatch]", log.LstdFlags)

	return nil
}
