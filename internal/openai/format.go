package openai

import (
	sdk "github.com/sashabaranov/go-openai"
	"github.com/charmbracelet/mods/internal/proto"
)

func fromProtoMessages(input []proto.Message) []sdk.ChatCompletionMessage {
	messages := make([]sdk.ChatCompletionMessage, 0, len(input))
	for _, message := range input {
		out := sdk.ChatCompletionMessage{
			Role:    message.Role,
			Content: message.Content,
		}

		if message.Role == proto.RoleTool && len(message.ToolCalls) > 0 {
			out.ToolCallID = message.ToolCalls[0].ID
		}
		if message.Role == proto.RoleAssistant {
			for _, call := range message.ToolCalls {
				out.ToolCalls = append(out.ToolCalls, sdk.ToolCall{
					ID:   call.ID,
					Type: sdk.ToolTypeFunction,
					Function: sdk.FunctionCall{
						Name:      call.Function.Name,
						Arguments: string(call.Function.Arguments),
					},
				})
			}
		}
		messages = append(messages, out)
	}
	return messages
}
