package ai

// AIProvider is an interface for AI providers
type AIProvider interface {
	Generate(prompt string) (string, error)
	GenerateWithSystem(systemPrompt, prompt string) (string, error)
	TestConnection() error
}

// GetProvider returns the appropriate AI provider based on config
func GetProvider(config *AIConfig) AIProvider {
	switch config.Provider {
	case "openai":
		return NewOpenAIClient(config.OpenAIKey, config.Model)
	case "claude":
		return NewClaudeClient(config.ClaudeKey, config.Model)
	case "ollama":
		fallthrough
	default:
		return NewOllamaClient(config.OllamaURL, config.Model)
	}
}
