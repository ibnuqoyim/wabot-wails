package ai

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AIConfig represents AI auto-reply configuration
type AIConfig struct {
	Enabled       bool     `json:"enabled"`
	Provider      string   `json:"provider"` // "ollama", "openai", "claude"
	OllamaURL     string   `json:"ollamaUrl"`
	OpenAIKey     string   `json:"openaiKey"`
	ClaudeKey     string   `json:"claudeKey"`
	Model         string   `json:"model"`
	SystemPrompt  string   `json:"systemPrompt"`
	WhitelistNums []string `json:"whitelistNums"`
}

const configFileName = "ai_config.json"

// LoadConfig loads AI configuration from file
func LoadConfig() (*AIConfig, error) {
	configPath := getConfigPath()

	// Default config
	config := &AIConfig{
		Enabled:       false,
		Provider:      "ollama",
		OllamaURL:     "http://localhost:11434",
		OpenAIKey:     "",
		ClaudeKey:     "",
		Model:         "llama2",
		SystemPrompt:  "You are a helpful assistant. Always respond in a friendly and professional manner.",
		WhitelistNums: []string{},
	}

	// Check if file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Create default config file
		if err := config.Save(); err != nil {
			return nil, fmt.Errorf("failed to create default config: %w", err)
		}
		return config, nil
	}

	// Read existing config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return config, nil
}

// Save saves the configuration to file
func (c *AIConfig) Save() error {
	configPath := getConfigPath()

	// Ensure directory exists
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// IsWhitelisted checks if a phone number is whitelisted
func (c *AIConfig) IsWhitelisted(phone string) bool {
	if len(c.WhitelistNums) == 0 {
		return false
	}

	// Extract phone number from JID format (e.g., "6282115645571@s.whatsapp.net" or "6282115645571:75@s.whatsapp.net")
	phoneNumber := phone
	if strings.Contains(phone, "@") {
		// Split by @ and take the first part
		parts := strings.Split(phone, "@")
		if len(parts) > 0 {
			// Also remove device ID if present (e.g., "6282115645571:75" -> "6282115645571")
			phoneNumber = strings.Split(parts[0], ":")[0]
		}
	}

	for _, num := range c.WhitelistNums {
		// Direct match
		if num == phoneNumber {
			return true
		}
		// Also check without country code (last digits)
		if len(phoneNumber) > 3 && len(num) > 3 {
			if phoneNumber[len(phoneNumber)-10:] == num[len(num)-10:] {
				return true
			}
		}
	}

	return false
}

// AddToWhitelist adds a number to the whitelist
func (c *AIConfig) AddToWhitelist(phone string) {
	if !c.IsWhitelisted(phone) {
		c.WhitelistNums = append(c.WhitelistNums, phone)
	}
}

// RemoveFromWhitelist removes a number from the whitelist
func (c *AIConfig) RemoveFromWhitelist(phone string) {
	filtered := []string{}
	for _, num := range c.WhitelistNums {
		if num != phone {
			filtered = append(filtered, num)
		}
	}
	c.WhitelistNums = filtered
}

func getConfigPath() string {
	// Get user home directory
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}

	return filepath.Join(home, ".wabot", configFileName)
}
