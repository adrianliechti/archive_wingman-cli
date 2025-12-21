package chat

import (
	"context"

	"github.com/adrianliechti/go-cli"
	"github.com/adrianliechti/wingman-cli/app"
	wingman "github.com/adrianliechti/wingman/pkg/client"
)

func Run(ctx context.Context, client *wingman.Client, model string) error {
	input := wingman.CompletionRequest{
		Model: model,

		CompleteOptions: wingman.CompleteOptions{},
	}

	if instructions := app.MustParseInstructions(); instructions != "" {
		input.Messages = append(input.Messages, wingman.SystemMessage(instructions))
	}

	cli.Info()

	for {
		prompt, err := cli.Text("", "")

		if err != nil {
			break
		}

		if prompt == "" {
			continue
		}

		cli.Info()

		input.Messages = append(input.Messages, wingman.UserMessage(prompt))

		acc := wingman.CompletionAccumulator{}

		for c, err := range client.Completions.NewStream(ctx, input) {
			if err != nil {
				return err
			}

			if c.Message != nil {
				print(c.Message.Text())
			}

			acc.Add(*c)
		}

		input.Messages = append(input.Messages, *acc.Result().Message)

		cli.Info()
		cli.Info()
		cli.Info()
	}

	return nil
}
