package mcp

import (
	"context"

	"github.com/adrianliechti/wingman-cli/pkg/resource"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (c *Client) Resources(ctx context.Context) ([]resource.Resource, error) {
	var result []resource.Resource

	for name := range c.transports {
		session, err := c.createSession(ctx, name)

		if err != nil {
			return nil, err
		}

		defer session.Close()

		resp, err := session.ListResources(ctx, nil)

		if err != nil {
			return nil, err
		}

		for _, r := range resp.Resources {
			resource := resource.Resource{
				URI: r.URI,

				Name:        r.Name,
				Description: r.Description,

				ContentType: r.MIMEType,

				Meta: r.Meta,

				Read: func(ctx context.Context) (any, error) {
					session, err := c.createSession(ctx, name)

					if err != nil {
						return nil, err
					}

					defer session.Close()

					return session.ReadResource(ctx, &mcp.ReadResourceParams{
						URI: r.URI,
					})
				},
			}

			result = append(result, resource)
		}
	}

	return result, nil
}
