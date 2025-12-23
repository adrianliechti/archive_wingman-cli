package util

import (
	"encoding/json"

	"github.com/adrianliechti/wingman-cli/pkg/tool"
	wingman "github.com/adrianliechti/wingman/pkg/client"
)

func ConvertTools(tools []tool.Tool) []wingman.Tool {
	var result []wingman.Tool

	for _, t := range tools {
		result = append(result, ConvertTool(t))
	}

	return result
}

func ConvertTool(t tool.Tool) wingman.Tool {
	var parameters map[string]any

	if data, err := t.Schema.MarshalJSON(); err == nil {
		json.Unmarshal(data, &parameters)
	}

	return wingman.Tool{
		Name:        t.Name,
		Description: t.Description,

		Parameters: parameters,
	}
}
