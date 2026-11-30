package proto

import "testing"

func TestStringer(t *testing.T) {
	messages := []Message{
		{
			Role:    RoleSystem,
			Content: "you are a medieval king",
		},
		{
			Role:    RoleUser,
			Content: "first 4 natural numbers",
		},
		{
			Role:    RoleAssistant,
			Content: "1, 2, 3, 4",
		},
		{
			Role:    RoleTool,
			Content: `{"the":"result"}`,
			ToolCalls: []ToolCall{
				{
					ID: "aaa",
					Function: Function{
						Name:      "myfunc",
						Arguments: []byte(`{"a":"b"}`),
					},
				},
			},
		},
		{
			Role:    RoleUser,
			Content: "as a json array",
		},
		{
			Role:    RoleAssistant,
			Content: "[ 1, 2, 3, 4 ]",
		},
		{
			Role:    RoleAssistant,
			Content: "something from an assistant",
		},
	}

	const want = "**System**: you are a medieval king\n\n" +
		"**User**: first 4 natural numbers\n\n" +
		"**Assistant**: 1, 2, 3, 4\n\n" +
		"\n> Ran tool: `myfunc`\n\n" +
		"**User**: as a json array\n\n" +
		"**Assistant**: [ 1, 2, 3, 4 ]\n\n" +
		"**Assistant**: something from an assistant\n\n"

	if got := Conversation(messages).String(); got != want {
		t.Fatalf("Conversation.String() mismatch:\n got: %q\nwant: %q", got, want)
	}
}
