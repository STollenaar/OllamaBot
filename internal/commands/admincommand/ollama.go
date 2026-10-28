package admincommand

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/stollenaar/ollamabot/internal/util"
	"github.com/stollenaar/ollamabot/internal/util/ollama"
)

func ollamaHandler(args discord.SlashCommandInteractionData, event *events.ApplicationCommandInteractionCreate) (components []discord.LayoutComponent) {
	switch *args.SubCommandName {
	case "list":
		models, err := ollama.ListModels(context.TODO())
		if err != nil {
			slog.Error("Error listing models: ", slog.Any("err", err))
			util.RespondWithError(event, err)
			return
		}

		for _, model := range models {
			components = append(components, discord.ContainerComponent{
				Components: []discord.ContainerSubComponent{
					discord.TextDisplayComponent{
						Content: fmt.Sprintf("### Name: %s", model.ID),
					},
				},
			})
		}

		if len(models) == 0 {
			components = append(components, discord.ContainerComponent{
				Components: []discord.ContainerSubComponent{
					discord.TextDisplayComponent{
						Content: "No Models Available",
					},
				},
			})
		}
	}
	return
}
