package handlers

import (
	"BotDuh/internal/service"
	"BotDuh/internal/transport/commands"
	"BotDuh/pkg/tools"
	"context"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"log/slog"
	"time"
)

type Handlers struct {
	aiService        service.AiService
	aiContextService service.AIContextService
	nicks            service.SergeyNicknamesService
	ctx              context.Context
	logger           *slog.Logger
}

func NewHandlers(ctx context.Context, aiService service.AiService, nicks service.SergeyNicknamesService,
	aiContext service.AIContextService) *Handlers {
	logger := ctx.Value("logger").(*slog.Logger)

	return &Handlers{
		aiService:        aiService,
		nicks:            nicks,
		ctx:              ctx,
		aiContextService: aiContext,
		logger:           logger,
	}
}

// SlashCommands - обработчик / команд
func (h *Handlers) SlashCommands(s *discordgo.Session, i *discordgo.InteractionCreate) {
	cmds := i.ApplicationCommandData()

	// Если direct сообщение, то скипаем
	chanl, err := s.Channel(i.ChannelID)
	if err != nil {
		h.logger.Error("Error getting channel", "error", err, "channelID", i.ChannelID, "place", tools.GetPlace())
		return
	}
	if chanl.Type == discordgo.ChannelTypeDM {
		h.logger.Debug("Slash command DM", "channel", i.ChannelID, "place", tools.GetPlace())
		return
	}

	switch cmds.Name {
	case commands.CommandDiscipline:
		h.logger.Info("Slash command Discipline", "user", i.Member.User.Username, "place", tools.GetPlace())

		newNickname := h.nicks.GetSergeyRandomNickname(h.ctx)

		if err = s.GuildMemberNickname(i.GuildID, commands.SergeyDiscordID, newNickname); err == nil {
			_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: fmt.Sprintf("Ник Сереги был изменен на %s", newNickname),
				},
			})
		} else {
			_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Нет вайбика менять ник Сереге пока что",
				},
			})
		}
	default:
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("слышь %s, ты мне мозги не еби, нет у меня такой команды", i.Member.User.Username),
			},
		})
	}
}

func (h *Handlers) MessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.Bot {
		return
	}
	chanl, err := s.Channel(m.ChannelID)
	if err != nil {
		h.logger.Error("Error getting channel", "error", err, "channel", m.ChannelID, "place", tools.GetPlace())
		return
	}
	if chanl.Type == discordgo.ChannelTypeDM {
		h.logger.Debug("Message DM", "user", m.Author.Username, "place", tools.GetPlace())
		return
	}

	h.logger.Info("Message Create", "user", m.Author.Username, "place", tools.GetPlace())

	if tools.MessageForBot(m.Content) {
		go func() {
			// Сохраняем сообщение для контекста
			ctx, cancel := context.WithTimeout(h.ctx, 10*time.Second)
			defer cancel()

			err = h.aiContextService.AddMessage(ctx, m.Author.Username, m.Content)
			if err != nil {
				h.logger.Error("Error to save message", "error", err, "user", m.Author.Username,
					"message", m.Content, "place", tools.GetPlace())
			}
		}()

		userCtx := context.WithValue(h.ctx, "user", m.Author.Username)

		response, err := h.aiService.Request(userCtx, m.Content)
		if err != nil {
			h.logger.Error("AI request failed", "error", err, "user", m.Author.Username, "place", tools.GetPlace())
			_, err = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Ты, %s, сынище, мне что-то писал, ну сходи нахуй.", m.Author.Username))
			return
		}
		_, err = s.ChannelMessageSend(m.ChannelID, response)
	}
	return
}

func (h *Handlers) MessageUpdate(s *discordgo.Session, m *discordgo.MessageUpdate) {

}

func (h *Handlers) MessageDelete(s *discordgo.Session, m *discordgo.MessageDelete) {

}

func (h *Handlers) MessageReaction(s *discordgo.Session, m *discordgo.MessageReactionAdd) {

}

func (h *Handlers) BotReady(s *discordgo.Session, m *discordgo.Ready) {
	h.logger.Info("Bot is ready", "place", tools.GetPlace())
	h.logger.Info("session", "sessionID", m.SessionID, "botID", m.User.ID, m.User.Username)
}
