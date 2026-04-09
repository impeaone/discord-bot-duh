package commands

import "github.com/bwmarrin/discordgo"

const SergeyDiscordID = "664192938460446730"

const CommandDiscipline = "discipline"
const CommandDisciplineDescription = "Серега провинился, эта команда меняет ему никнейм"

func BotCommands() []*discordgo.ApplicationCommand {
	return []*discordgo.ApplicationCommand{
		{
			Name:        CommandDiscipline,
			Description: CommandDisciplineDescription,
		},
	}
}
