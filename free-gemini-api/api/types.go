package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"goapi/gemini"
	"strings"
)

type OpenAIToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type OpenAIToolCall struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Function OpenAIToolCallFunction `json:"function"`
}

type OpenAIChatMessage struct {
	Role             string          `json:"role"`
	Content          json.RawMessage `json:"content,omitempty"`
	ReasoningContent *string         `json:"reasoning_content,omitempty"`
	Name             string          `json:"name,omitempty"`
	ToolCallID       string          `json:"tool_call_id,omitempty"`
	ToolCalls        []OpenAIToolCall `json:"tool_calls,omitempty"`
}

// FlattenContent converts an OpenAI content field (a plain string, or an array
// of content parts as sent by AI-SDK clients such as OpenCode/Vercel AI) into
// plain text. Clients like OpenCode send:
//   "content": [{"type": "text", "text": "..."}]
// which fails to bind into a *string and yields "Invalid request".
func FlattenContent(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var parts []map[string]any
	if err := json.Unmarshal(raw, &parts); err == nil {
		var b strings.Builder
		for _, p := range parts {
			if t, ok := p["text"].(string); ok {
				b.WriteString(t)
			}
		}
		return b.String()
	}
	return string(raw)
}

// decodeDataURL decodes a "data:<mime>;base64,<payload>" URL.
// ponytail: data URLs only. Remote http(s) images are not fetched — add that
// if a client actually needs it.
func decodeDataURL(u string) ([]byte, string, bool) {
	if !strings.HasPrefix(u, "data:") {
		return nil, "", false
	}
	comma := strings.Index(u, ",")
	if comma < 0 {
		return nil, "", false
	}
	meta, payload := u[5:comma], u[comma+1:]
	if !strings.Contains(meta, "base64") {
		return nil, "", false
	}
	mime := meta
	if i := strings.Index(meta, ";"); i > 0 {
		mime = meta[:i]
	}
	if mime == "" {
		mime = "image/png"
	}
	b, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, "", false
	}
	return b, mime, true
}

// ExtractImages pulls image parts out of OpenAI content arrays. FlattenContent
// keeps only the text, so without this the image half of a vision request is
// silently discarded. Accepts both shapes clients send:
//   {"type":"image_url","image_url":{"url":"data:..."}}
//   {"type":"image_url","imageUrl":{"url":"data:..."}}
func ExtractImages(msgs []OpenAIChatMessage) []gemini.ImageInput {
	var out []gemini.ImageInput
	for _, m := range msgs {
		if !strings.EqualFold(m.Role, "user") || len(m.Content) == 0 {
			continue
		}
		var parts []map[string]any
		if err := json.Unmarshal(m.Content, &parts); err != nil {
			continue
		}
		for _, p := range parts {
			url := ""
			for _, key := range []string{"image_url", "imageUrl"} {
				if v, ok := p[key].(map[string]any); ok {
					if s, ok := v["url"].(string); ok {
						url = s
					}
				}
			}
			if url == "" {
				if s, ok := p["url"].(string); ok {
					url = s
				}
			}
			data, mime, ok := decodeDataURL(url)
			if !ok {
				continue
			}
			ext := ".png"
			if i := strings.LastIndex(mime, "/"); i >= 0 && i+1 < len(mime) {
				ext = "." + mime[i+1:]
			}
			out = append(out, gemini.ImageInput{
				Data:     data,
				Filename: fmt.Sprintf("image_%d%s", len(out), ext),
				MimeType: mime,
			})
		}
	}
	return out
}

// contentRawString marshals a Go string into a RawMessage JSON string literal
// for outbound response messages.
func contentRawString(s string) json.RawMessage {
	b, _ := json.Marshal(s)
	return json.RawMessage(b)
}

type OpenAIChatCompletionRequest struct {
	Model      string              `json:"model"`
	Messages   []OpenAIChatMessage `json:"messages"`
	Tools      []map[string]any    `json:"tools,omitempty"`
	ToolChoice any                 `json:"tool_choice,omitempty"`
	Stream     bool                `json:"stream"`
	User       *string             `json:"user,omitempty"`
}

type OpenAIChoice struct {
	Index        int               `json:"index"`
	Message      OpenAIChatMessage `json:"message"`
	FinishReason string            `json:"finish_reason"`
}

type OpenAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type OpenAIChatCompletionResponse struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Created int64          `json:"created"`
	Model   string         `json:"model"`
	Choices []OpenAIChoice `json:"choices"`
	Usage   *OpenAIUsage   `json:"usage,omitempty"`
}

type OpenAIDelta struct {
	Role             string           `json:"role,omitempty"`
	Content          string           `json:"content,omitempty"`
	ReasoningContent string           `json:"reasoning_content,omitempty"`
	ToolCalls        []OpenAIToolCall `json:"tool_calls,omitempty"`
}

type OpenAIStreamChoice struct {
	Index        int         `json:"index"`
	Delta        OpenAIDelta `json:"delta"`
	FinishReason string      `json:"finish_reason,omitempty"`
}

type OpenAIChatCompletionChunk struct {
	ID      string               `json:"id"`
	Object  string               `json:"object"`
	Created int64                `json:"created"`
	Model   string               `json:"model"`
	Choices []OpenAIStreamChoice `json:"choices"`
}

type ImageGenerationRequest struct {
	Prompt         string `json:"prompt"`
	Model          string `json:"model"`
	N              int    `json:"n"`
	Size           string `json:"size"`
	ResponseFormat string `json:"response_format"`
	UserID         string `json:"user_id"`
}

type ImageData struct {
	URL     string `json:"url,omitempty"`
	B64JSON string `json:"b64_json,omitempty"`
}

type ImageGenerationResponse struct {
	Created int64       `json:"created"`
	Data    []ImageData `json:"data"`
}
