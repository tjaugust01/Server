package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

func InitDB(db *sql.DB) error {
	schemaPath := "init-db/schema.sql"
	script, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("schema.sql nicht gefunden: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(string(script))
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("fehler beim ausführen des schemas: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("fehler beim commit: %w", err)
	}

	fmt.Println("✅ Datenbank erfolgreich initialisiert und committed.")
	return nil
}

func CheckIfInitialized(db *sql.DB) bool {
	var exists bool
	query := `SELECT EXISTS (
        SELECT FROM information_schema.tables 
        WHERE table_schema = 'public' 
        AND table_name = 'messages'
    );`

	err := db.QueryRow(query).Scan(&exists)
	if err != nil {
		fmt.Printf("❌ Fehler beim Check: %v\n", err)
		return true
	}

	fmt.Printf("🔍 CheckIfInitialized: Gefunden = %v\n", exists)
	return exists
}
