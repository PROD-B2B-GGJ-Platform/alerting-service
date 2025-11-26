package config

import "os"

type Config struct {
	ServerAddress      string
	AlertmanagerURL    string
	SlackWebhookURL    string
	EmailSMTPHost      string
	EmailSMTPPort      string
	PagerDutyToken     string
}

func Load() *Config {
	return &Config{
		ServerAddress:      getEnv("SERVER_ADDRESS", ":8103"),
		AlertmanagerURL:    getEnv("ALERTMANAGER_URL", "http://alertmanager:9093"),
		SlackWebhookURL:    getEnv("SLACK_WEBHOOK_URL", ""),
		EmailSMTPHost:      getEnv("EMAIL_SMTP_HOST", "smtp.gmail.com"),
		EmailSMTPPort:      getEnv("EMAIL_SMTP_PORT", "587"),
		PagerDutyToken:     getEnv("PAGERDUTY_TOKEN", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

