package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTranslateUsesBearerAuthorizationAndV1BaseURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("unexpected content type: %q", got)
		}

		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "openai/gpt-oss-120b" {
			t.Fatalf("unexpected model: %q", req.Model)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer server.Close()

	client := &MimoClient{httpClient: server.Client()}
	translated, err := client.Translate(context.Background(), Config{
		TranslationBaseURL: server.URL + "/v1",
		TranslationAPIKey:  "test-key",
		TranslationModel:   "openai/gpt-oss-120b",
		SpeechBaseURL:      defaultBaseURL,
		SpeechAPIKey:       defaultAPIKey,
		SpeechModel:        defaultSpeechModel,
		TargetLanguage:     defaultTargetLanguage,
	}, "中文", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if translated != "ok" {
		t.Fatalf("unexpected translation: %q", translated)
	}
}

func TestTextToSpeechUsesSeparateSpeechConfig(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer speech-key" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		if got := r.Header.Get("api-key"); got != "speech-key" {
			t.Fatalf("unexpected api-key header: %q", got)
		}

		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "custom-tts" {
			t.Fatalf("unexpected model: %q", req.Model)
		}
		if req.Audio == nil {
			t.Fatal("missing audio config")
		}
		if req.Audio.Format != "wav" {
			t.Fatalf("unexpected audio format: %q", req.Audio.Format)
		}
		if len(req.Messages) != 1 {
			t.Fatalf("unexpected messages: %#v", req.Messages)
		}
		if req.Messages[0].Role != "assistant" || req.Messages[0].Content != "hello" {
			t.Fatalf("expected only target text in assistant message, got %#v", req.Messages[0])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"audio":{"data":"UklGRg=="}}}]}`))
	}))
	defer server.Close()

	client := &MimoClient{httpClient: server.Client()}
	audio, err := client.TextToSpeech(context.Background(), Config{
		TranslationBaseURL: "https://translation.invalid",
		TranslationAPIKey:  "translation-key",
		TranslationModel:   defaultTranslationModel,
		SpeechBaseURL:      server.URL,
		SpeechAPIKey:       "speech-key",
		SpeechModel:        "custom-tts",
		TargetLanguage:     defaultTargetLanguage,
	}, "hello")
	if err != nil {
		t.Fatal(err)
	}
	if string(audio) != "RIFF" {
		t.Fatalf("unexpected audio bytes: %q", audio)
	}
}

func TestCompletionURLAcceptsRootV1AndFullEndpoint(t *testing.T) {
	tests := map[string]string{
		"https://integrate.api.nvidia.com":                     "https://integrate.api.nvidia.com/v1/chat/completions",
		"https://integrate.api.nvidia.com/v1":                  "https://integrate.api.nvidia.com/v1/chat/completions",
		"https://integrate.api.nvidia.com/v1/chat/completions": "https://integrate.api.nvidia.com/v1/chat/completions",
	}

	for input, want := range tests {
		got, err := completionURL(input)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("completionURL(%q) = %q, want %q", input, got, want)
		}
	}
}
