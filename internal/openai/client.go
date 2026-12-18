package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"gyarb_1/internal/metering"
)

const defaultBaseURL = "https://api.openai.com/v1"

var ErrNoAPIKey = errors.New("no OpenAI API key configured")

type Reasoning struct {
	Effort string `json:"effort,omitempty"`
}

type ResponseRequest struct {
	Model        string     `json:"model,omitempty"`
	Input        string     `json:"input"`
	Instructions string     `json:"instructions,omitempty"`
	Temperature  *float64   `json:"temperature,omitempty"`
	Reasoning    *Reasoning `json:"reasoning,omitempty"`
	Store        *bool      `json:"store,omitempty"`
	ServiceTier  string     `json:"service_tier,omitempty"`
}

type Client struct {
	APIKey     string
	HTTPClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		APIKey: strings.TrimSpace(apiKey), HTTPClient: &http.Client{Timeout: 5 * time.Minute},
	}
}

func LoadAPIKey(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrNoAPIKey
		}
		return "", fmt.Errorf("cannot read API key file: %w", err)
	}
	key := strings.Trim(strings.TrimSpace(string(b)), `"'`)
	if key == "" {
		return "", ErrNoAPIKey
	}
	return key, nil
}

func (c *Client) CreateResponse(ctx context.Context, request ResponseRequest) (metering.Record, error) {
	if c.APIKey == "" {
		return metering.Record{}, ErrNoAPIKey
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return metering.Record{}, fmt.Errorf("could not encode OpenAI request: %w", err)
	}
	started := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, defaultBaseURL+"/responses", bytes.NewReader(payload))
	if err != nil {
		return metering.Record{}, fmt.Errorf("create OpenAI request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return metering.Record{}, fmt.Errorf("could not call OpenAI: %w", err)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	_ = resp.Body.Close()
	if err != nil {
		return metering.Record{}, fmt.Errorf("could not read OpenAI response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return metering.Record{}, fmt.Errorf("OpenAI returned HTTP %d", resp.StatusCode)
	}
	record := metering.Record{
		DurationMillis: time.Since(started).Milliseconds(), RequestedModel: request.Model,
		Temperature: request.Temperature, HTTPStatus: resp.StatusCode,
	}
	if request.Reasoning != nil {
		record.ReasoningEffort = request.Reasoning.Effort
	}
	var envelope struct {
		Output []struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Usage metering.Usage `json:"usage"`
	}
	if json.Valid(body) {
		_ = json.Unmarshal(body, &envelope)
	}
	record.Usage = envelope.Usage
	for _, item := range envelope.Output {
		for _, content := range item.Content {
			if content.Type == "output_text" {
				record.OutputText += content.Text
			}
		}
	}
	return record, nil
}
