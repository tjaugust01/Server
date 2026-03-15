package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `db:"id"`
	Username  string    `db:"username"`
	TokenHash string    `db:"token_hash"`
	CreatedAt time.Time `db:"created_at"`
}

type Friendship struct {
	UserID1   uuid.UUID `db:"user_id_1"`
	UserID2   uuid.UUID `db:"user_id_2"`
	Status    string    `db:"status"` // pending, accepted
	CreatedAt time.Time `db:"created_at"`
}

type Server struct {
	ID      uuid.UUID `db:"id"`
	Name    string    `db:"name"`
	Type    string    `db:"type"` // PUBLIC, PRIVATE_GROUP, DM
	OwnerID uuid.UUID `db:"owner_id"`
}

type ServerMember struct {
	ServerID uuid.UUID `db:"server_id"`
	UserID   uuid.UUID `db:"user_id"`
	Role     string    `db:"role"` // admin, member
	JoinedAt time.Time `db:"joined_at"`
}

type Channel struct {
	ID       uuid.UUID `db:"id"`
	ServerID uuid.UUID `db:"server_id"`
	Name     *string   `db:"name"` // Pointer wegen Nullable (DM hat evt. keinen Namen)
	Type     string    `db:"type"` // text, voice
}

type Message struct {
	ID                 int64           `db:"id"`
	ChannelID          uuid.UUID       `db:"channel_id"`
	SenderID           uuid.UUID       `db:"sender_id"`
	Content            string          `db:"content"`
	AttachmentMetadata json.RawMessage `db:"attachment_metadata"` // Nullable JSONB
	CreatedAt          time.Time       `db:"created_at"`
}

type ReadReceipt struct {
	UserID            uuid.UUID `db:"user_id"`
	ChannelID         uuid.UUID `db:"channel_id"`
	LastReadMessageID int64     `db:"last_read_message_id"`
}
