package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	defaultBaseURL          = ""
	defaultAPIKey           = ""
	defaultTranslationModel = "mimo-v2.5-pro"
	defaultSpeechModel      = "mimo-v2.5-tts"
	defaultTargetLanguage   = "英文"
	defaultUIScale          = 1.0
)

type Config struct {
	BaseURL            string  `json:"base_url,omitempty"`
	APIKey             string  `json:"api_key,omitempty"`
	TranslationBaseURL string  `json:"translation_base_url"`
	TranslationAPIKey  string  `json:"translation_api_key"`
	TranslationModel   string  `json:"translation_model"`
	SpeechBaseURL      string  `json:"speech_base_url"`
	SpeechAPIKey       string  `json:"speech_api_key"`
	SpeechModel        string  `json:"speech_model"`
	TargetLanguage     string  `json:"target_language"`
	AlwaysOnTop        bool    `json:"always_on_top"`
	UIScale            float32 `json:"ui_scale"`
}

func DefaultConfig() Config {
	return Config{
		TranslationBaseURL: defaultBaseURL,
		TranslationAPIKey:  defaultAPIKey,
		TranslationModel:   defaultTranslationModel,
		SpeechBaseURL:      defaultBaseURL,
		SpeechAPIKey:       defaultAPIKey,
		SpeechModel:        defaultSpeechModel,
		TargetLanguage:     defaultTargetLanguage,
		AlwaysOnTop:        false,
		UIScale:            defaultUIScale,
	}
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "deepin-translator", "config.json"), nil
}

func LoadConfig() Config {
	path, err := configPath()
	if err != nil {
		return DefaultConfig()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig()
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig()
	}
	return normalizeConfig(cfg)
}

func SaveConfig(cfg Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if path == "" {
		return errors.New("配置路径为空")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(normalizeConfig(cfg), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func normalizeConfig(cfg Config) Config {
	defaults := DefaultConfig()
	if cfg.TranslationBaseURL == "" {
		cfg.TranslationBaseURL = cfg.BaseURL
	}
	if cfg.TranslationAPIKey == "" {
		cfg.TranslationAPIKey = cfg.APIKey
	}
	if cfg.SpeechBaseURL == "" {
		cfg.SpeechBaseURL = cfg.BaseURL
	}
	if cfg.SpeechAPIKey == "" {
		cfg.SpeechAPIKey = cfg.APIKey
	}
	if cfg.TranslationBaseURL == "" {
		cfg.TranslationBaseURL = defaults.TranslationBaseURL
	}
	if cfg.TranslationAPIKey == "" {
		cfg.TranslationAPIKey = defaults.TranslationAPIKey
	}
	if cfg.TranslationModel == "" {
		cfg.TranslationModel = defaults.TranslationModel
	}
	if cfg.SpeechBaseURL == "" {
		cfg.SpeechBaseURL = defaults.SpeechBaseURL
	}
	if cfg.SpeechAPIKey == "" {
		cfg.SpeechAPIKey = defaults.SpeechAPIKey
	}
	if cfg.SpeechModel == "" {
		cfg.SpeechModel = defaults.SpeechModel
	}
	if cfg.TargetLanguage == "" {
		cfg.TargetLanguage = defaults.TargetLanguage
	}
	if cfg.UIScale < 0.75 || cfg.UIScale > 1.5 {
		cfg.UIScale = defaults.UIScale
	}
	cfg.BaseURL = ""
	cfg.APIKey = ""
	return cfg
}
