package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const completionsPath = "/v1/chat/completions"
const v1CompletionsPath = "/chat/completions"

type MimoClient struct {
	httpClient *http.Client
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
	Audio    *audioConfig  `json:"audio,omitempty"`
}

type audioConfig struct {
	Format string `json:"format"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string      `json:"content"`
			Audio   *audioValue `json:"audio"`
		} `json:"message"`
		Delta struct {
			Content string      `json:"content"`
			Audio   *audioValue `json:"audio"`
		} `json:"delta"`
	} `json:"choices"`
}

type audioValue struct {
	Data       string `json:"data"`
	Transcript string `json:"transcript"`
	ID         string `json:"id"`
}

func NewMimoClient() *MimoClient {
	return &MimoClient{httpClient: &http.Client{Timeout: 90 * time.Second}}
}

func (c *MimoClient) Translate(ctx context.Context, cfg Config, targetLanguage string, input string) (string, error) {
	content := fmt.Sprintf("请将以下内容翻译为%s。只输出译文，不要解释：\n%s", targetLanguage, input)
	req := chatRequest{
		Model: cfg.TranslationModel,
		Messages: []ChatMessage{{
			Role:    "user",
			Content: content,
		}},
		Stream: false,
	}

	data, contentType, err := c.doCompletion(ctx, cfg.TranslationBaseURL, cfg.TranslationAPIKey, req)
	if err != nil {
		return "", err
	}
	text, err := parseTextResponse(data, contentType)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(text), nil
}

func (c *MimoClient) TextToSpeech(ctx context.Context, cfg Config, text string) ([]byte, error) {
	req := chatRequest{
		Model: cfg.SpeechModel,
		Messages: []ChatMessage{{
			Role:    "assistant",
			Content: text,
		}},
		Audio: &audioConfig{
			Format: "wav",
		},
		Stream: false,
	}

	data, contentType, err := c.doCompletion(ctx, cfg.SpeechBaseURL, cfg.SpeechAPIKey, req)
	if err != nil {
		return nil, err
	}
	return parseAudioResponse(data, contentType)
}

func (c *MimoClient) doCompletion(ctx context.Context, baseURL string, apiKey string, payload chatRequest) ([]byte, string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, "", err
	}

	endpoint, err := completionURL(baseURL)
	if err != nil {
		return nil, "", err
	}

	return postJSON(ctx, c.httpClient, endpoint, apiKey, body)
}

func completionURL(baseURL string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmed == "" {
		return "", errors.New("base_url 不能为空")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", err
	}
	if parsed.Scheme == "" {
		trimmed = "https://" + trimmed
	}
	if strings.HasSuffix(trimmed, completionsPath) {
		return trimmed, nil
	}
	if strings.HasSuffix(trimmed, "/v1") {
		return trimmed + v1CompletionsPath, nil
	}
	return trimmed + completionsPath, nil
}

func postJSON(ctx context.Context, client *http.Client, endpoint string, apiKey string, body []byte) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if strings.TrimSpace(apiKey) != "" {
		trimmedAPIKey := strings.TrimSpace(apiKey)
		req.Header.Set("Authorization", "Bearer "+trimmedAPIKey)
		req.Header.Set("api-key", trimmedAPIKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return data, resp.Header.Get("Content-Type"), nil
}

func parseTextResponse(data []byte, contentType string) (string, error) {
	if isEventStream(contentType, data) {
		return parseTextSSE(data)
	}

	var resp chatResponse
	if err := json.Unmarshal(data, &resp); err == nil {
		var builder strings.Builder
		for _, choice := range resp.Choices {
			builder.WriteString(choice.Message.Content)
			builder.WriteString(choice.Delta.Content)
		}
		if strings.TrimSpace(builder.String()) != "" {
			return builder.String(), nil
		}
	}

	trimmed := strings.TrimSpace(string(data))
	if trimmed != "" {
		return trimmed, nil
	}
	return "", errors.New("翻译响应为空")
}

func parseTextSSE(data []byte) (string, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	var builder strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var chunk chatResponse
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		for _, choice := range chunk.Choices {
			builder.WriteString(choice.Delta.Content)
			builder.WriteString(choice.Message.Content)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if strings.TrimSpace(builder.String()) == "" {
		return "", errors.New("流式翻译响应为空")
	}
	return builder.String(), nil
}

func parseAudioResponse(data []byte, contentType string) ([]byte, error) {
	if bytes.HasPrefix(data, []byte("RIFF")) || strings.Contains(contentType, "audio/") || strings.Contains(contentType, "octet-stream") {
		return data, nil
	}

	if isEventStream(contentType, data) {
		return parseAudioSSE(data)
	}

	var resp chatResponse
	if err := json.Unmarshal(data, &resp); err == nil {
		var audio strings.Builder
		for _, choice := range resp.Choices {
			if choice.Message.Audio != nil {
				audio.WriteString(choice.Message.Audio.Data)
			}
			if choice.Delta.Audio != nil {
				audio.WriteString(choice.Delta.Audio.Data)
			}
		}
		if strings.TrimSpace(audio.String()) != "" {
			return decodeAudioData(audio.String())
		}
	}

	return decodeAudioData(string(data))
}

func parseAudioSSE(data []byte) ([]byte, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 64*1024*1024)
	var audio strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var chunk chatResponse
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Audio != nil {
				audio.WriteString(choice.Delta.Audio.Data)
			}
			if choice.Message.Audio != nil {
				audio.WriteString(choice.Message.Audio.Data)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(audio.String()) == "" {
		return nil, errors.New("语音响应中没有音频数据")
	}
	return decodeAudioData(audio.String())
}

func decodeAudioData(raw string) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "data:audio/wav;base64,")
	trimmed = strings.TrimPrefix(trimmed, "data:audio/pcm;base64,")
	trimmed = strings.TrimPrefix(trimmed, "data:audio/mpeg;base64,")
	trimmed = strings.ReplaceAll(trimmed, "\n", "")
	trimmed = strings.ReplaceAll(trimmed, "\r", "")
	if trimmed == "" {
		return nil, errors.New("语音响应为空")
	}

	decoded, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(trimmed)
	}
	if err != nil {
		return nil, fmt.Errorf("无法解析语音响应：%w", err)
	}
	return decoded, nil
}

func isEventStream(contentType string, data []byte) bool {
	return strings.Contains(contentType, "text/event-stream") || bytes.Contains(data, []byte("data:"))
}
