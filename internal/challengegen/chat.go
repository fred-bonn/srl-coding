package challengegen

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type chatGenerator struct {
	name   string
	url    string
	model  string
	apiKey string
	// requireParams routes only to providers that support every parameter in
	// the request (OpenRouter-only; other endpoints ignore it).
	requireParams bool
}

func (g chatGenerator) GenerateChallenge(ctx context.Context, topic string, existing []string) (Challenge, error) {
	prompt, err := buildPrompt(topic, existing)
	if err != nil {
		return Challenge{}, err
	}

	reqBody := chatRequest{
		Model:          g.model,
		Messages:       []chatMessage{{Role: "user", Content: prompt}},
		Temperature:    0.2,
		MaxTokens:      16000,
		ResponseFormat: challengeResponseFormat(),
	}
	if g.requireParams {
		reqBody.Provider = &providerPrefs{RequireParameters: true}
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return Challenge{}, fmt.Errorf("encoding request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.url, bytes.NewReader(body))
	if err != nil {
		return Challenge{}, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Challenge{}, fmt.Errorf("calling %s: %w", g.name, err)
	}
	defer resp.Body.Close()

	content, err := decodeResponse(g.name, resp)
	if err != nil {
		return Challenge{}, err
	}

	var challenge Challenge
	if err := json.Unmarshal([]byte(stripJSONFences(content)), &challenge); err != nil {
		return Challenge{}, fmt.Errorf("parsing generated challenge: %w", err)
	}
	if !challenge.valid() {
		return Challenge{}, errors.New("generated challenge is incomplete: every field must be non-empty and topics must have at least one entry")
	}
	return challenge, nil
}

//go:embed prompt.md
var promptTemplate string

//go:embed samples/*.json
var samplesFS embed.FS

func buildPrompt(topic string, existing []string) (string, error) {
	_, template, ok := strings.Cut(promptTemplate, "\n---\n")
	if !ok {
		return "", errors.New("prompt.md is missing the --- separator before the template")
	}

	var b strings.Builder
	b.WriteString(strings.Replace(template, "{TOPIC}", topic, 1))
	if len(existing) > 0 {
		b.WriteString("\n\nExisting challenges for this topic: produce one clearly distinct from every one of them, never reusing their scenario, names, or input data.\n")
		for _, assignment := range existing {
			b.WriteString("\n- ")
			b.WriteString(assignment)
		}
	}
	b.WriteString("\n\nExample outputs:\n")

	entries, err := samplesFS.ReadDir("samples")
	if err != nil {
		return "", fmt.Errorf("reading samples: %w", err)
	}
	for _, entry := range entries {
		sample, err := samplesFS.ReadFile("samples/" + entry.Name())
		if err != nil {
			return "", fmt.Errorf("reading sample %s: %w", entry.Name(), err)
		}
		b.WriteString("\n")
		b.Write(sample)
		b.WriteString("\n")
	}
	return b.String(), nil
}

func stripJSONFences(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	if i := strings.Index(s, "\n"); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimSuffix(strings.TrimSpace(s), "```")
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	Temperature    float64        `json:"temperature"`
	MaxTokens      int            `json:"max_tokens"`
	ResponseFormat responseFormat `json:"response_format"`
	Provider       *providerPrefs `json:"provider,omitempty"`
}

type providerPrefs struct {
	RequireParameters bool `json:"require_parameters"`
}

type responseFormat struct {
	Type       string     `json:"type"`
	JSONSchema jsonSchema `json:"json_schema"`
}

type jsonSchema struct {
	Name   string       `json:"name"`
	Strict bool         `json:"strict"`
	Schema schemaObject `json:"schema"`
}

type schemaObject struct {
	Type       string                    `json:"type"`
	Properties map[string]schemaProperty `json:"properties"`
	Required   []string                  `json:"required"`
	// false matches strict mode, which rejects undeclared properties.
	AdditionalProperties bool `json:"additionalProperties"`
}

type schemaProperty struct {
	Type        string          `json:"type"`
	Description string          `json:"description,omitempty"`
	Items       *schemaProperty `json:"items,omitempty"`
}

func challengeResponseFormat() responseFormat {
	return responseFormat{
		Type: "json_schema",
		JSONSchema: jsonSchema{
			Name:   "challenge",
			Strict: true,
			Schema: schemaObject{
				Type: "object",
				Properties: map[string]schemaProperty{
					"assignment":    {Type: "string", Description: "Instructions for the learner: the required behaviour, special return values, and edge cases, without revealing the solution"},
					"starter_code":  {Type: "string", Description: "Valid, runnable Python with the learner's functions and classes as stubs"},
					"test_code":     {Type: "string", Description: "A pytest suite importing from main that the solution code must pass"},
					"solution_code": {Type: "string", Description: "A complete, correct implementation matching the starter_code signatures"},
					"difficulty":    {Type: "integer", Description: "How hard the challenge is for a beginner-to-intermediate learner, from 1 (easiest) to 10 (hardest)"},
					"topics":        {Type: "array", Description: "Short, lowercase topic names", Items: &schemaProperty{Type: "string"}},
				},
				Required: []string{"assignment", "starter_code", "test_code", "solution_code", "difficulty", "topics"},
			},
		},
	}
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func decodeResponse(name string, resp *http.Response) (string, error) {
	var cr chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return "", fmt.Errorf("decoding %s response (status %d): %w", name, resp.StatusCode, err)
	}
	if cr.Error != nil && cr.Error.Message != "" {
		return "", fmt.Errorf("%s error: %s", name, cr.Error.Message)
	}
	if len(cr.Choices) == 0 {
		return "", fmt.Errorf("%s returned no choices (status %d)", name, resp.StatusCode)
	}
	choice := cr.Choices[0]
	if choice.Message.Content == "" {
		if choice.FinishReason == "length" {
			return "", fmt.Errorf("%s hit the max token limit before producing content (status %d)", name, resp.StatusCode)
		}
		return "", fmt.Errorf("%s returned no content (status %d, finish reason %q)", name, resp.StatusCode, choice.FinishReason)
	}
	return choice.Message.Content, nil
}
