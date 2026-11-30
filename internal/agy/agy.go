// Package agy adapts the official Antigravity CLI headless interface to Mods streams.
package agy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"

	"github.com/charmbracelet/mods/internal/proto"
	"github.com/charmbracelet/mods/internal/stream"
)

var _ stream.Client = (*Client)(nil)

// Config selects the installed Antigravity CLI executable.
type Config struct {
	Command string
}

// Client delegates requests to the official Antigravity CLI. Authentication,
// transport, model access and tool execution remain owned by agy.
type Client struct {
	command string
}

// New creates an Antigravity CLI client.
func New(config Config) *Client {
	command := strings.TrimSpace(config.Command)
	if command == "" {
		command = "agy"
	}
	return &Client{command: command}
}

// Request implements stream.Client.
func (c *Client) Request(ctx context.Context, request proto.Request) stream.Stream {
	runCtx, cancel := context.WithCancel(ctx)
	s := &responseStream{
		ctx:      runCtx,
		cancel:   cancel,
		chunks:   make(chan proto.Chunk, 16),
		messages: append([]proto.Message(nil), request.Messages...),
	}
	go s.run(c.command, request)
	return s
}

type responseStream struct {
	ctx    context.Context
	cancel context.CancelFunc
	chunks chan proto.Chunk

	current  proto.Chunk
	mu       sync.RWMutex
	err      error
	messages []proto.Message
}

type cliEvent struct {
	Event      string `json:"event"`
	StepUpdate struct {
		StepType  string `json:"step_type"`
		TextDelta string `json:"text_delta"`
	} `json:"step_update"`
	Result struct {
		Status   string `json:"status"`
		Response string `json:"response"`
		Error    string `json:"error"`
	} `json:"result"`
}

func (s *responseStream) run(command string, request proto.Request) {
	var (
		output       strings.Builder
		resultStatus string
		resultError  string
		resultText   string
		stderr       bytes.Buffer
		runErr       error
	)

	prompt := proto.Conversation(request.Messages).String()
	if strings.TrimSpace(prompt) == "" {
		runErr = fmt.Errorf("agy: no prompt messages")
	} else {
		args := []string{"-p", prompt, "--output-format", "stream-json"}
		if request.Model != "" {
			args = append(args, "--model", request.Model)
		}
		cmd := exec.CommandContext(s.ctx, command, args...)

		var stdout io.ReadCloser
		var stderrPipe io.ReadCloser
		stdout, runErr = cmd.StdoutPipe()
		if runErr == nil {
			stderrPipe, runErr = cmd.StderrPipe()
		}
		if runErr == nil {
			runErr = cmd.Start()
		}
		if runErr == nil {
			stderrDone := make(chan error, 1)
			go func() {
				_, err := io.Copy(&stderr, stderrPipe)
				stderrDone <- err
			}()

			scanner := bufio.NewScanner(stdout)
			scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
			for scanner.Scan() {
				var event cliEvent
				if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
					runErr = fmt.Errorf("agy: invalid stream-json event: %w", err)
					break
				}
				switch event.Event {
				case "step_update":
					if event.StepUpdate.StepType == "agent_response" && event.StepUpdate.TextDelta != "" {
						if !s.send(event.StepUpdate.TextDelta) {
							break
						}
						output.WriteString(event.StepUpdate.TextDelta)
					}
				case "result":
					resultStatus = event.Result.Status
					resultError = event.Result.Error
					resultText = event.Result.Response
				}
				if s.ctx.Err() != nil {
					break
				}
			}
			if err := scanner.Err(); err != nil && runErr == nil {
				runErr = fmt.Errorf("agy: reading output: %w", err)
			}

			waitErr := cmd.Wait()
			if err := <-stderrDone; err != nil && runErr == nil {
				runErr = fmt.Errorf("agy: reading diagnostics: %w", err)
			}
			if runErr == nil && resultStatus != "" && resultStatus != "SUCCESS" {
				if resultError == "" {
					resultError = "Antigravity ended with status " + resultStatus
				}
				runErr = fmt.Errorf("agy: %s", resultError)
			}
			if runErr == nil && waitErr != nil {
				detail := strings.TrimSpace(stderr.String())
				if detail == "" {
					detail = waitErr.Error()
				}
				runErr = fmt.Errorf("agy: %s", detail)
			}
			if runErr == nil && output.Len() == 0 && resultText != "" {
				if s.send(resultText) {
					output.WriteString(resultText)
				}
			}
			if runErr == nil && output.Len() == 0 {
				detail := strings.TrimSpace(stderr.String())
				if detail == "" {
					detail = "Antigravity returned no response"
				}
				runErr = fmt.Errorf("agy: %s", detail)
			}
		}
	}

	if s.ctx.Err() != nil {
		runErr = nil
	}
	s.mu.Lock()
	s.err = runErr
	if output.Len() > 0 {
		s.messages = append(s.messages, proto.Message{
			Role:    proto.RoleAssistant,
			Content: output.String(),
		})
	}
	s.mu.Unlock()
	close(s.chunks)
}

func (s *responseStream) send(text string) bool {
	select {
	case s.chunks <- proto.Chunk{Content: text}:
		return true
	case <-s.ctx.Done():
		return false
	}
}

// Next implements stream.Stream.
func (s *responseStream) Next() bool {
	chunk, ok := <-s.chunks
	if !ok {
		return false
	}
	s.current = chunk
	return true
}

// Current implements stream.Stream.
func (s *responseStream) Current() (proto.Chunk, error) {
	if s.current.Content == "" {
		return proto.Chunk{}, stream.ErrNoContent
	}
	return s.current, nil
}

// Close implements stream.Stream.
func (s *responseStream) Close() error {
	s.cancel()
	return nil
}

// Err implements stream.Stream.
func (s *responseStream) Err() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.err
}

// Messages implements stream.Stream.
func (s *responseStream) Messages() []proto.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]proto.Message(nil), s.messages...)
}

// CallTools implements stream.Stream. agy owns its own agent tools.
func (s *responseStream) CallTools() []proto.ToolCallStatus {
	return nil
}
