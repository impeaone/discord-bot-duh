package nicknames

import (
	"BotDuh/internal/repository"
	"context"
	"log/slog"
	"time"
)

const ErrorNickname = "Серега Лошочек"
const DefaultTimeOut = 5 * time.Second

type SergeyNicknames struct {
	nicks  repository.SergeyNicknamesRepository
	logger *slog.Logger
}

func NewSergeyNicknamesService(nicks repository.SergeyNicknamesRepository, logger *slog.Logger) *SergeyNicknames {
	return &SergeyNicknames{
		nicks:  nicks,
		logger: logger,
	}
}

func (sn *SergeyNicknames) GetSergeyRandomNickname(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, DefaultTimeOut)
	defer cancel()

	nickname, err := sn.nicks.GetSergeyNicknameRandom(ctx)
	if err != nil {
		return ErrorNickname
	}

	return nickname
}
