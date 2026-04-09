package sqlite

import (
	"BotDuh/internal/models"
	"context"
	"database/sql"
)

type MessagesRepository struct {
	db *sql.DB
}

func NewMessagesRepository(db *sql.DB) *MessagesRepository {
	return &MessagesRepository{db: db}
}

func (mr *MessagesRepository) GetMessagesByLimit(ctx context.Context, count int) ([]models.Message, error) {
	query := "SELECT user_name, message, created_at FROM messages ORDER BY id DESC LIMIT ?"
	var messages []models.Message

	rows, err := mr.db.QueryContext(ctx, query, count)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	for rows.Next() {
		var message models.Message
		err = rows.Scan(&message.Username, &message.Content, &message.CreatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}

	return messages, nil
}
func (mr *MessagesRepository) SaveMessage(ctx context.Context, message models.Message) error {
	query := `INSERT INTO messages(user_name, message, created_at) VALUES(?, ?, ?)`

	_, err := mr.db.ExecContext(ctx, query, message.Username, message.Content, message.CreatedAt)
	if err != nil {
		return err
	}
	return nil
}
