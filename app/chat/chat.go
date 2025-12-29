package chat

import (
	"context"

	"github.com/adrianliechti/wingman-cli/app"
	"github.com/adrianliechti/wingman-cli/pkg/agent"

	"github.com/adrianliechti/go-cli"
	wingman "github.com/adrianliechti/wingman/pkg/client"
)

func Run(ctx context.Context, client *wingman.Client, model string) error {
	tools := app.MustConnectTools(ctx)
	instructions := app.MustParseInstructions()

	cli.Info()
	cli.Info("🤗 Hello, I'm your AI Assistant")
	cli.Info()

	for _, tool := range tools {
		println("🛠️ " + tool.Name)
	}

	cli.Info()

	return agent.Run(ctx, client, model, instructions, tools)
}
