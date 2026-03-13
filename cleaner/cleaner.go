package cleaner

import (
	"database/sql"
	"db-cleanup-batch/config"
	"db-cleanup-batch/logger"
	"fmt"
	"time"
)

type Result struct {
	Deleted int
	Dur     time.Duration
	ErrFlag bool
}

func Run(db *sql.DB, cfg *config.Config) Result {
	logger.Log.Println("----Batch started----")
	start := time.Now()
	deleted := 0
	errFlag := false
	chunk := 1

	for {
		logger.Log.Printf("Processing chunk %d\n", chunk)
		rowsDeleted, err := deleteChunk(db, cfg)
		if err != nil {
			logger.Log.Printf("Erro in chunk %d: %v", chunk, err)
			errFlag = true
			break
		}

		if rowsDeleted == 0 {
			logger.Log.Printf("No rows to delete")
			break
		}

		deleted += rowsDeleted
		logger.Log.Printf("Chunk %d deleted %d rows\n", chunk, rowsDeleted)
		chunk++
		time.Sleep(time.Duration(cfg.SleepMS) * time.Millisecond)
	}

	return Result{
		Deleted: deleted,
		Dur:     time.Since(start),
		ErrFlag: errFlag,
	}

}

// deleteChunk-> Private helper called by Run() onl
func deleteChunk(db *sql.DB, cfg *config.Config) (int, error) {

	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("Error starting process: %w", err)
	}

	query := `DELETE FROM records WHERE status=? AND created_at < NOW() - INTERVAL 3 DAY LIMIT ?`
	result, err := tx.Exec(query, cfg.CleanStatus, cfg.BatchSize)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("Error while executing deletion: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("Error while getting rows affected: %w", err)
	}

	//In the below if condition we use ";" it is basically we are declaring a variable called err and assigning the value of tx.Commit() to it, and then we are checking if err is not nil, if it is not nil then we return an error. This is a common pattern in Go for handling errors that occur during a transaction commit.
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("Error while committing transaction: %w", err)
	}

	return int(rowsAffected), nil
}
