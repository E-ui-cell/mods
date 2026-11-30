// Package openai adapts the OpenAI-compatible Chat Completions SDK
// to Mods' provider stream interface.
package openai

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	sdk "github.com/sashabaranov/go-openai"
	"github.com/charmbracelet/mods/internal/proto"
	"github.com/charmbracelet/mods/internal/stream"
)

var _ stream.Client = (*Client)(nil)

// Config configures the upstream OpenAI-compatible Go SDK.
type Config struct {
	AuthToken  string
	BaseURL    string
	HTTPClient *http.Client
}

// Client wraps the upstream SDK.
// APIError is the SDK's structured API error.
type APIError = sdk.APIError

type Client struct {
	*sdk.Client
}

// New creates an SDK-backed client.
func New(config Config) *Client {
	sdkConfig := sdk.DefaultConfig(config.AuthToken)
	if config.BaseURL != "" {
		sdkConfig.BaseURL = config.BaseURL
	}
	if config.HTTPClient != nil {
		sdkConfig.HTTPClient = config.HTTPClient
	}
	return &Client{Client: sdk.NewClientWithConfig(sdkConfig)}
}

// Request starts a streamed Chat Completions request.
func (c *Client) Request(ctx context.Context, request proto.Request) stream.Stream {
	body := sdk.ChatCompletionRequest{
		Model:    request.Model,
		User:     request.User,
		Messages: fromProtoMessages(request.Messages),
		Stop:     request.Stop,
		Stream:   true,
	}
	if request.Temperature != nil {
		body.Temperature = float32(*request.Temperature)
	}
	if request.TopP != nil {
		body.TopP = float32(*request.TopP)
	}
	if request.MaxTokens != nil {
		body.MaxTokens = int(*request.MaxTokens)
	}
	if request.API == "openai" && request.ResponseFormat != nil && *request.ResponseFormat == "json" {
		body.ResponseFormat = &sdk.ChatCompletionResponseFormat{
			Type: sdk.ChatCompletionResponseFormatTypeJSONObject,
		}
	}

	upstream, err := c.CreateChatCompletionStream(ctx, body)
	if err != nil {
		return &ResponseStream{
			messages: append([]proto.Message(nil), request.Messages...),
			err:      err,
			done:     true,
		}
	}
	return &ResponseStream{
		upstream: upstream,
		messages: append([]proto.Message(nil), request.Messages...),
	}
}

// ResponseStream converts SDK stream events into Mods chunks.
type ResponseStream struct {
	upstream *sdk.ChatCompletionStream
	messages []proto.Message
	output   strings.Builder
	current  proto.Chunk
	err      error
	done     bool
	stored   bool
}

// Next advances the upstream stream.
func (s *ResponseStream) Next() bool {
	if s.done || s.upstream == nil {
		return false
	}

	event, err := s.upstream.Recv()
	if err != nil {
		s.done = true
		if !errors.Is(err, io.EOF) {
			s.err = err
		}
		s.storeAssistantMessage()
		return false
	}

	s.current = proto.Chunk{}
	if len(event.Choices) > 0 {
		s.current.Content = event.Choices[0].Delta.Content
		if s.current.Content != "" {
			s.output.WriteString(s.current.Content)
		}
	}
	return true
}

// Current returns the most recently received text chunk.
func (s *ResponseStream) Current() (proto.Chunk, error) {
	if s.current.Content == "" {
		return proto.Chunk{}, stream.ErrNoContent
	}
	return s.current, nil
}

// Close closes the SDK stream.
func (s *ResponseStream) Close() error {
	if s.upstream == nil {
		return nil
	}
	return s.upstream.Close()
}

// Err returns the upstream streaming error.
func (s *ResponseStream) Err() error { return s.err }

// Messages returns the conversation including the completed assistant reply.
func (s *ResponseStream) Messages() []proto.Message {
	return append([]proto.Message(nil), s.messages...)
}

// CallTools is currently empty because this provider build does not expose Mods tools.
func (s *ResponseStream) CallTools() []proto.ToolCallStatus { return nil }

func (s *ResponseStream) storeAssistantMessage() {
	if s.stored {
		return
	}
	s.stored = true
	if s.output.Len() == 0 {
		return
	}
	s.messages = append(s.messages, proto.Message{
		Role:    proto.RoleAssistant,
		Content: s.output.String(),
	})
}
