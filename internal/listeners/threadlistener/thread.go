package threadlistener

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/stollenaar/ollamabot/internal/database"
	"github.com/stollenaar/ollamabot/internal/util"
	"github.com/stollenaar/ollamabot/internal/util/ollama"
)

func Listener(event *events.GuildMessageCreate) {
	if event.Message.Author.ID == event.Client().ID() {
		return
	}

	thread, err := database.GetThread(event.ChannelID.String())
	if err != nil {
		if err != sql.ErrNoRows {
			slog.Error("Error fetching thread:", slog.Any("err", err))
		}
		return
	}

	event.Client().Rest.SendTyping(event.ChannelID)

	history := append(thread.Messages, ollama.Message{Role: ollama.RoleUser, Content: event.Message.Content})

	var request []ollama.Message
	if thread.Prompt != "" {
		request = append(request, ollama.Message{Role: ollama.RoleSystem, Content: thread.Prompt})
	}
	request = append(request, history...)

	reply, err := ollama.Chat(context.TODO(), thread.ModelName, request)
	if err != nil {
		slog.Error("Error generating response:", slog.Any("err", err))
		reply.Content = "Something went wrong talking to the model."
	} else {
		history = append(history, reply)
		if err := database.UpdateThreadMessages(thread.ThreadID, ollama.TrimHistory(history)); err != nil {
			slog.Error("Error updating thread messages:", slog.Any("err", err))
		}
	}

	for _, content := range util.BreakContent(reply.Content, 2000) {
		_, err = event.Client().Rest.CreateMessage(event.ChannelID, discord.MessageCreate{
			MessageReference: &discord.MessageReference{
				MessageID: &event.MessageID,
				ChannelID: &event.ChannelID,
				GuildID:   &event.GuildID,
			},
			Content: content,
		})
		if err != nil {
			slog.Error("Error sending the response:", slog.Any("err", err), slog.String("body", content))
		}
	}
}
