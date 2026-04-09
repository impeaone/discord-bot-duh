package service

import "context"

type AiService interface {
	Request(ctx context.Context, prompt string) (string, error)
}

type SergeyNicknamesService interface {
	GetSergeyRandomNickname(ctx context.Context) string
}

type AIContextService interface {
	AddMessage(ctx context.Context, userName, message string) error
	GetCtxString(ctx context.Context) (string, error)
}
