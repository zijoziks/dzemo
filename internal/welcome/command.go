package welcome

import (
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/omit"
	"github.com/zijoziks/dzemo/internal/logger"
)

const (
	modalID        = "welcome_modal"
	messageInputID = "welcome_message"
)

var Command = discord.SlashCommandCreate{
	Name:                     "welcome",
	Description:              "Edit the message sent to new members",
	DefaultMemberPermissions: omit.NewPtr(discord.PermissionManageGuild),
}

func NewCommandHandler(store *Store) func(event *events.ApplicationCommandInteractionCreate) {
	return func(event *events.ApplicationCommandInteractionCreate) {
		input := discord.NewParagraphTextInput(messageInputID).
			WithValue(store.Get()).
			WithMaxLength(1900).
			WithRequired(true)

		label := discord.NewLabel("Message", input).
			WithDescription("{user} is replaced with a mention of the new member.")

		modal := discord.NewModalCreate(modalID, "Welcome message", label)

		if err := event.Modal(modal); err != nil {
			logger.Logger.Error("failed to open welcome modal", "error", err)
		}
	}
}

func NewModalHandler(store *Store) func(event *events.ModalSubmitInteractionCreate) {
	return func(event *events.ModalSubmitInteractionCreate) {
		if event.Data.CustomID != modalID {
			return
		}

		message := strings.TrimSpace(event.Data.Text(messageInputID))
		if message == "" {
			reply(event, "The welcome message can't be empty")
			return
		}

		if err := store.Set(message); err != nil {
			logger.Logger.Error("failed to save message", "error", err)
			reply(event, "Failed to save message")
			return
		}

		logger.Logger.Info("welcome message updated", "user", event.User().Username)
		reply(event, "Welcome message saved")
	}
}

func reply(event *events.ModalSubmitInteractionCreate, content string) {
	if err := event.CreateMessage(discord.NewMessageCreate().
		WithContent(content).
		WithEphemeral(true),
	); err != nil {
		logger.Logger.Error("failed to reply to modal submit", "error", err)
	}
}
