package complete

import (
	"context"
	"strings"

	"github.com/adrianliechti/go-cli"
	wingman "github.com/adrianliechti/wingman/pkg/client"
)

func Run(ctx context.Context, client *wingman.Client, model, prompt string) error {
	prompt = strings.TrimSpace(prompt)

	if prompt == "" {
		return nil
	}

	cli.Info()

	input := wingman.CompletionRequest{
		Model: model,

		Messages: []wingman.Message{
			wingman.UserMessage(prompt),
		},

		CompleteOptions: wingman.CompleteOptions{},
	}

	for c, err := range client.Completions.NewStream(ctx, input) {
		if err != nil {
			return err
		}

		if c.Message != nil {
			print(c.Message.Text())
		}
	}

	cli.Info()

	return nil
}
