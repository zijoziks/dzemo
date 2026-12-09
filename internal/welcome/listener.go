package welcome

import (
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/snowflake/v2"
	"github.com/zijoziks/dzemo/internal/logger"
)

func NewListener(channelID snowflake.ID, store *Store) func(event *events.GuildMemberJoin) {
	return func(event *events.GuildMemberJoin) {
		message := store.Get()
		if message == "" {
			logger.Logger.Info("no welcome message set, skipping")
			return
		}

		content := strings.ReplaceAll(message, "{user}", event.Member.Mention())

		_, err := event.Client().Rest.CreateMessage(channelID, discord.NewMessageCreate().WithContent(content))
		if err != nil {
			logger.Logger.Error("failed to send welcome message", "error", err)
		} else {
			logger.Logger.Info("sent welcome message")
		}
	}
}
