package db

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // Wichtig: Der pure Treiber wird nur importiert, nicht direkt aufgerufen
	"log"
	"time"
)

/*
 * Description: Baut eine Verbindung zur PostgreSQL-Datenbank auf und konfiguriert
 * das Connection-Pooling für maximale Performance.
 * Input: dsn (string) - Der Data Source Name (z.B. "postgres://user:pass@localhost/db?sslmode=disable")
 * Output: *sqlx.DB - Die einsatzbereite, thread-sichere Datenbankverbindung.
 * Requirement: Gültiger Connection-String.
 * Usage: dbConn := db.ConnectDatabase("postgres://...")
 */
func ConnectDatabase(dsn string) *sqlx.DB {
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalf("Datenbankverbindung fehlgeschlagen: %v", err)
	}

	// Performance Best-Practices für Connection Pooling
	db.SetMaxOpenConns(25)                 // Max gleichzeitige Verbindungen zur DB
	db.SetMaxIdleConns(25)                 // Verbindungen, die offen gehalten werden
	db.SetConnMaxLifetime(5 * time.Minute) // Verbindungen nach 5 Min erneuern

	err = db.Ping()
	if err != nil {
		log.Fatalf("Datenbank antwortet nicht auf Ping: %v", err)
	}

	log.Println("Erfolgreich mit PostgreSQL verbunden.")
	return db
}
