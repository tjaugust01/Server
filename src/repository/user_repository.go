package repository

import (
	"chat/src/models"
	"context"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

/*
 * Description: Ruft einen Nutzer anhand seiner exakten UUID ab.
 * Input: ctx (context.Context) - Kontext für Timeouts/Cancellation.
 * id (uuid.UUID) - Die gesuchte Nutzer-ID.
 * Output: (*models.User, error) - Der Nutzer oder ein SQL-Fehler (z.B. sql.ErrNoRows).
 * Requirement: Funktionierende DB-Verbindung.
 * Usage: user, err := userRepo.GetUserByID(ctx, myUUID)
 */
func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	// GetContext erwartet genau 1 Resultat. sqlx mappt die Spalten direkt ins Struct.
	err := r.db.GetContext(ctx, &user, "SELECT * FROM users WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

/*
 * Description: Erstellt einen neuen Nutzer atomar in der Datenbank.
 * Input: ctx (context.Context) - Kontext für Timeouts.
 * username (string) - Der eindeutige Nutzername.
 * tokenHash (string) - Gehashtes Token oder Passwort.
 * Output: (uuid.UUID, error) - Die von der DB generierte UUID oder Fehler (z.B. Unique Constraint verletzt).
 * Requirement: username darf in der DB noch nicht existieren.
 * Usage: newID, err := userRepo.CreateUser(ctx, "Tom", "hashed_abc123")
 */
func (r *UserRepository) CreateUser(ctx context.Context, username, tokenHash string) (uuid.UUID, error) {
	var newID uuid.UUID
	query := `INSERT INTO users (username, token_hash) VALUES ($1, $2) RETURNING id`

	err := r.db.QueryRowContext(ctx, query, username, tokenHash).Scan(&newID)
	if err != nil {
		return uuid.Nil, err
	}

	return newID, nil
}
