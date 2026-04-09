package repository

import (
	"BotDuh/internal/models"
	"context"
)

type SergeyNicknamesRepository interface {
	GetSergeyNicknameByID(ctx context.Context, id int) (string, error)
	GetSergeyNicknameRandom(ctx context.Context) (string, error)
}

type MessagesRepository interface {
	GetMessagesByLimit(ctx context.Context, count int) ([]models.Message, error)
	SaveMessage(ctx context.Context, message models.Message) error
}
