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

// ResponseRequest is what is sent to the openAI api.
type ResponseRequest struct {
	Model        string     `json:"model,omitempty"`
	Input        string     `json:"input"`
	Instructions string     `json:"instructions,omitempty"`
	Temperature  *float64   `json:"temperature,omitempty"`
	Reasoning    *Reasoning `json:"reasoning,omitempty"`
	Store        *bool      `json:"store,omitempty"`
	//openAI api saves nothing, prevents it being a receive-and-fetch situation
	//counterproductive to the purpose of the research
	ServiceTier string `json:"service_tier,omitempty"`
	//needed for all tests to run on the same processing tier
}

// Client the struct which is used to make requests to the OpenAI API
type Client struct {
	APIKey     string
	HTTPClient *http.Client
}

// NewClient starts a new OpenAI client
func NewClient(apiKey string) *Client {
	return &Client{
		APIKey: strings.TrimSpace(apiKey), HTTPClient: &http.Client{Timeout: 5 * time.Minute},
	}
}

func LoadAPIKey(path string) (string, error) {
	//read GPT_KEY.txt
	b, err := os.ReadFile(path)
	//error check
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrNoAPIKey
		}
		return "", fmt.Errorf("cannot read API key file: %w", err)
	}
	//Simple trimming for accuracy
	key := strings.Trim(strings.TrimSpace(string(b)), `"'`)
	//Check if empty
	if key == "" {
		return "", ErrNoAPIKey
	}
	return key, nil
}

// CreateResponse A study observation is one prompt and one delivery attempt.
func (c *Client) CreateResponse(ctx context.Context, request ResponseRequest) (metering.Record, error) {
	// if no api key
	if c.APIKey == "" {
		return metering.Record{}, ErrNoAPIKey
	}
	//encode request to JSON
	payload, err := json.Marshal(request)
	if err != nil {
		return metering.Record{}, fmt.Errorf("could not encode OpenAI request: %w", err)
	}
	//record start time
	started := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, defaultBaseURL+"/responses", bytes.NewReader(payload))
	if err != nil {
		return metering.Record{}, fmt.Errorf("create OpenAI request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	//call OpenAI API and receive response
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return metering.Record{}, fmt.Errorf("could not call OpenAI: %w", err)
	}
	//limit to 32 MiB, but read the response
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	//close the network connection to OpenAI
	_ = resp.Body.Close()
	if err != nil {
		return metering.Record{}, fmt.Errorf("could not read OpenAI response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return metering.Record{}, fmt.Errorf("OpenAI returned HTTP %d", resp.StatusCode)
	}
	//creates metering record, logs time taken, configuration and http status
	record := metering.Record{
		DurationMillis: time.Since(started).Milliseconds(), RequestedModel: request.Model,
		Temperature: request.Temperature, HTTPStatus: resp.StatusCode,
	}
	//or else if reasoning is used log that instead
	if request.Reasoning != nil {
		record.ReasoningEffort = request.Reasoning.Effort
	}
	//declaring a variable envelope with an anonymous struct
	//logs parts of the json response we want exact
	var envelope struct {
		Output []struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Usage metering.Usage `json:"usage"`
	}
	//unmarshal the response
	if json.Valid(body) {
		_ = json.Unmarshal(body, &envelope)
	}
	//save response usage data
	record.Usage = envelope.Usage
	//whenever we find output_text,
	//aka our raw code output, append to record.OutputText
	for _, item := range envelope.Output {
		for _, content := range item.Content {
			if content.Type == "output_text" {
				record.OutputText += content.Text
			}
		}
	}
	//return total output
	return record, nil
}
