package sqlite

import (
	"database/sql"
	"log"
	"time"
)

type CleanModel struct {
	DB *sql.DB
}

func (m *CleanModel) StartSessionCleanup(db *sql.DB, interval time.Duration, stop <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := cleanupExpiredSessions(db); err != nil {
				log.Printf("Error cleaning up sessions: %v", err)
			} else {
				log.Println("Cleaned up expired sessions")
			}
		case <-stop:
			log.Println("Stopping session cleanup goroutine")
			return
		}
	}
}

func cleanupExpiredSessions(db *sql.DB) error {
	_, err := db.Exec(`delete from sessions where expires_on < datetime('now','localtime')`)
	return err
}
