package promptcommand

import (
	"context"
	"iter"
	"log/slog"
	"maps"
	"slices"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/stollenaar/ollamabot/internal/database"
	"github.com/stollenaar/ollamabot/internal/util"
	"github.com/stollenaar/ollamabot/internal/util/ollama"
)

var (
	PromptCmd = PromptCommand{
		Name:        "prompt",
		Description: "Prompt command to query the LLM",
	}
)

type PromptCommand struct {
	Name        string
	Description string
}

func (p PromptCommand) Handler(event *events.ApplicationCommandInteractionCreate) {
	models, err := database.ListPlatformModels()

	if err != nil {
		slog.Error("Error fetching models: ", slog.Any("err", err))

		err := event.CreateMessage(discord.MessageCreate{
			Flags: util.ConfigFile.SetEphemeral() | discord.MessageFlagIsComponentsV2,
			Components: []discord.LayoutComponent{
				discord.TextDisplayComponent{
					Content: "error fetching models",
				},
			},
		})

		if err != nil {
			slog.Error("Error deferring: ", slog.Any("err", err))
		}
		return
	}

	err = event.Modal(discord.ModalCreate{
		CustomID: "prompt",
		Title:    "Submit Prompt",
		Components: []discord.LayoutComponent{
			discord.LabelComponent{
				Label: "Select Model",
				Component: discord.StringSelectMenuComponent{
					CustomID: "model",
					Options:  modelsToOptions(slices.Collect(maps.Keys(models))),
				},
			},
			discord.LabelComponent{
				Label: "Prompt",
				Component: discord.TextInputComponent{
					CustomID: "prompt",
					Style:    discord.TextInputStyleParagraph,
					Required: true,
				},
			},
			discord.LabelComponent{
				Label: "Context",
				Component: discord.StringSelectMenuComponent{
					CustomID: "context",
					Options: []discord.StringSelectMenuOption{
						{
							Label: "New Context",
							Value: "new_context",
						},
						{
							Label:   "Current Context",
							Value:   "current_context",
							Default: true,
						},
					},
				},
			},
		},
	})
	if err != nil {
		slog.Error("Error creating modal: ", slog.Any("err", err))
	}
}

func (p PromptCommand) ModalHandler(event *events.ModalSubmitInteractionCreate) {
	err := event.DeferCreateMessage(util.ConfigFile.SetEphemeral() == discord.MessageFlagEphemeral)

	if err != nil {
		slog.Error("Error deferring: ", slog.Any("err", err))
		return
	}

	submittedData := extractModalSubmitData(event.Data.AllComponents())
	slog.Info("Received prompt submission",
		slog.String("model", submittedData["model"]),
		slog.String("prompt", submittedData["prompt"]),
	)

	err = database.AddHistory(database.History{
		ModelName: submittedData["model"],
		UserID:    event.User().ID.String(),
		Prompt:    submittedData["prompt"],
	})

	if err != nil {
		slog.Error("Error saving history: ", slog.Any("err", err))
	}

	var history []ollama.Message
	if submittedData["context"] == "current_context" {
		history = database.GetContext(event.User().ID.String(), submittedData["model"])
	}
	history = append(history, ollama.Message{Role: ollama.RoleUser, Content: submittedData["prompt"]})

	reply, err := ollama.Chat(context.TODO(), submittedData["model"], history)
	if err != nil {
		slog.Error("Error generating response:", slog.Any("err", err))
		reply.Content = "Something went wrong talking to the model."
	} else {
		err = database.SetContext(database.UserContext{
			UserID:    event.User().ID.String(),
			ModelName: submittedData["model"],
			Messages:  ollama.TrimHistory(append(history, reply)),
		})
		if err != nil {
			slog.Error("Error updating context:", slog.Any("err", err))
		}
	}

	// Getting around the 4096 character embed limit
	var embeds []discord.Embed
	for _, content := range util.BreakContent(reply.Content, 4096) {
		embeds = append(embeds, discord.Embed{
			Description: content,
		})
	}

	_, err = event.Client().Rest.UpdateInteractionResponse(event.ApplicationID(), event.Token(), discord.MessageUpdate{
		Embeds: &embeds,
	})
	if err != nil {
		slog.Error("Error editing the response:", slog.Any("err", err), slog.String("body", reply.Content))
	}
}

func (p PromptCommand) CreateCommandArguments() []discord.ApplicationCommandOption {
	return nil
}

func modelsToOptions(models []string) (options []discord.StringSelectMenuOption) {
	for _, model := range models {
		options = append(options, discord.StringSelectMenuOption{
			Label: model,
			Value: model,
		})
	}
	return
}

func extractModalSubmitData(components iter.Seq[discord.Component]) map[string]string {
	formData := make(map[string]string)
	for component := range components {
		switch c := component.(type) {
		case discord.TextInputComponent:
			formData[c.CustomID] = c.Value
		case discord.StringSelectMenuComponent:
			formData[c.CustomID] = c.Values[0]
		}
	}
	return formData
}
