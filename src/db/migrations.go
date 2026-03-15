package db

import (
	"github.com/jmoiron/sqlx"
	"log"
)

/*
 * Description: Führt das initiale PostgreSQL-Schema-Setup aus. Erstellt Enums und Tabellen
 * streng nach dem normalisierten ERM, falls diese noch nicht existieren.
 * Input: db (*sqlx.DB) - Die aktive Datenbankverbindung.
 * Output: None - Panics bei kritischen SQL-Fehlern.
 * Requirement: PostgreSQL Server muss erreichbar sein.
 * Usage: db.InitSchema(dbConn)
 */
func InitSchema(db *sqlx.DB) {
	schema := `
	-- UUID Extension aktivieren
	CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

	-- Enum sicher erstellen (Postgres Workaround für IF NOT EXISTS bei Types)
	DO $$ BEGIN
		CREATE TYPE server_type AS ENUM ('PUBLIC', 'PRIVATE_GROUP', 'DM');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		username VARCHAR(50) UNIQUE NOT NULL,
		token_hash TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS friendships (
		user_id_1 UUID REFERENCES users(id) ON DELETE CASCADE,
		user_id_2 UUID REFERENCES users(id) ON DELETE CASCADE,
		status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'accepted', 'blocked')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (user_id_1, user_id_2)
	);

	CREATE TABLE IF NOT EXISTS servers (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		name VARCHAR(100) NOT NULL,
		type server_type NOT NULL,
		owner_id UUID REFERENCES users(id) ON DELETE SET NULL
	);

	CREATE TABLE IF NOT EXISTS server_members (
		server_id UUID REFERENCES servers(id) ON DELETE CASCADE,
		user_id UUID REFERENCES users(id) ON DELETE CASCADE,
		role VARCHAR(20) NOT NULL,
		joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (server_id, user_id)
	);

	CREATE TABLE IF NOT EXISTS channels (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		server_id UUID REFERENCES servers(id) ON DELETE CASCADE,
		name VARCHAR(100),
		type VARCHAR(20) NOT NULL CHECK (type IN ('text', 'voice'))
	);

	-- id nutzt BIGSERIAL für Auto-Inkrement bei Nachrichten (besser sortierbar als UUIDs)
	CREATE TABLE IF NOT EXISTS messages (
		id BIGSERIAL PRIMARY KEY,
		channel_id UUID REFERENCES channels(id) ON DELETE CASCADE,
		sender_id UUID REFERENCES users(id) ON DELETE CASCADE,
		content TEXT NOT NULL,
		attachment_metadata JSONB,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS read_receipts (
		user_id UUID REFERENCES users(id) ON DELETE CASCADE,
		channel_id UUID REFERENCES channels(id) ON DELETE CASCADE,
		last_read_message_id BIGINT REFERENCES messages(id) ON DELETE CASCADE,
		PRIMARY KEY (user_id, channel_id)
	);
	`

	_, err := db.Exec(schema)
	if err != nil {
		log.Fatalf("Migration fehlgeschlagen: %v", err)
	}
	log.Println("PostgreSQL Schema erfolgreich initialisiert/verifiziert.")
}
