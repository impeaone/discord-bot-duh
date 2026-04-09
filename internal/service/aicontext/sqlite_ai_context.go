package aicontext

import (
	"BotDuh/internal/models"
	"BotDuh/internal/repository"
	"context"
	"fmt"
	"time"
)

const ContextLength = 15

type SqliteAIContext struct {
	messageRepo repository.MessagesRepository
}

func NewSqliteAIContext(messageRepo repository.MessagesRepository) *SqliteAIContext {
	return &SqliteAIContext{messageRepo}
}

func (ctxAI *SqliteAIContext) AddMessage(ctx context.Context, userName, message string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()
	var res = make(chan error, 1)
	go func() {
		defer close(res)
		res <- ctxAI.messageRepo.SaveMessage(ctx, models.Message{
			Username:  userName,
			Content:   message,
			CreatedAt: time.Now(),
		})
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-res:
		return err
	}
}

func (ctxAI *SqliteAIContext) GetCtxString(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()
	var errs = make(chan error, 1)
	var res = make(chan []models.Message, 1)
	go func() {
		defer close(res)
		defer close(errs)

		messages, err := ctxAI.messageRepo.GetMessagesByLimit(ctx, ContextLength)
		if err != nil {
			errs <- err
			return
		}
		res <- messages
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case msgs := <-res:
		var contextString = fmt.Sprintf("Предыдущие %d сообщений:\n", len(msgs))
		for _, msg := range msgs {
			contextString += fmt.Sprintf("%s: %s, %s\n", msg.Username, msg.Content, msg.CreatedAt.Format("2006-01-02 15:04:13"))
		}
		return contextString, nil
	case err := <-errs:
		return "", err
	}
}
