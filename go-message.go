package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// Config holds the application configuration from environment variables
type Config struct {
	UserID   string
	Token    string
	APIUrl   string
	Platform string
	BotName  string
}

// Message represents the message structure for different platforms
type Message struct {
	Text     string `json:"text,omitempty"`
	Content  string `json:"content,omitempty"`
	Channel  string `json:"channel,omitempty"`
	ChatID   string `json:"chat_id,omitempty"`
	UserID   string `json:"user_id,omitempty"`
	Username string `json:"username,omitempty"`
}

// loadConfig reads configuration from environment variables
func loadConfig() (*Config, error) {
	config := &Config{
		UserID:   os.Getenv("USER_ID"),
		Token:    os.Getenv("TOKEN"),
		APIUrl:   os.Getenv("API_URL"),
		Platform: os.Getenv("PLATFORM"),
		BotName:  os.Getenv("BOT_NAME"),
	}

	// Set default platform if not specified
	if config.Platform == "" {
		config.Platform = "telegram"
	}

	// Validate required fields
	if config.UserID == "" {
		return nil, fmt.Errorf("USER_ID environment variable is required")
	}
	if config.Token == "" {
		return nil, fmt.Errorf("TOKEN environment variable is required")
	}

	// Set default API URLs based on platform
	if config.APIUrl == "" {
		switch config.Platform {
		case "slack":
			config.APIUrl = "https://slack.com/api/chat.postMessage"
		case "discord":
			config.APIUrl = "https://discord.com/api/v10/channels/%s/messages"
		case "telegram":
			config.APIUrl = "https://api.telegram.org/bot%s/sendMessage"
		default:
			return nil, fmt.Errorf("unsupported platform: %s or provide API_URL", config.Platform)
		}
	}

	return config, nil
}

// createMessage creates a message payload based on the platform
func createMessage(config *Config, text string) interface{} {
	switch config.Platform {
	case "slack":
		return Message{
			Text:     text,
			Channel:  config.UserID,
			Username: config.BotName,
		}
	case "discord":
		return Message{
			Content: text,
		}
	case "telegram":
		return Message{
			ChatID: config.UserID,
			Text:   text,
		}
	default:
		// Generic message format
		return Message{
			Text:   text,
			UserID: config.UserID,
		}
	}
}

// sendMessage sends the message to the specified platform
func sendMessage(config *Config, message string) error {
	// Create the message payload
	payload := createMessage(config, message)

	// Marshal to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// Prepare the API URL
	apiURL := config.APIUrl
	switch config.Platform {
	case "discord":
		apiURL = fmt.Sprintf(config.APIUrl, config.UserID)
	case "telegram":
		apiURL = fmt.Sprintf(config.APIUrl, config.Token)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers based on platform
	switch config.Platform {
	case "slack":
		req.Header.Set("Authorization", "Bearer "+config.Token)
		req.Header.Set("Content-Type", "application/json")
	case "discord":
		req.Header.Set("Authorization", "Bot "+config.Token)
		req.Header.Set("Content-Type", "application/json")
	case "telegram":
		req.Header.Set("Content-Type", "application/json")
	default:
		req.Header.Set("Authorization", "Bearer "+config.Token)
		req.Header.Set("Content-Type", "application/json")
	}

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	fmt.Printf("Message sent successfully! Status: %d\n", resp.StatusCode)
	return nil
}

func main() {
	// Check if message is provided as command line argument
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run go-message.go \"Your message here\"")
		fmt.Println("\nRequired environment variables:")
		fmt.Println("  USER_ID    - The user/channel/chat ID to send the message to")
		fmt.Println("  TOKEN      - Authentication token for the API")
		fmt.Println("\nOptional environment variables:")
		fmt.Println("  PLATFORM   - Platform type (slack, discord, telegram) [default: slack]")
		fmt.Println("  API_URL    - Custom API endpoint URL")
		fmt.Println("  BOT_NAME   - Custom Bot Name")
		fmt.Println("\nExample:")
		fmt.Println("  export USER_ID=\"C1234567890\"")
		fmt.Println("  export TOKEN=\"xoxb-your-slack-token\"")
		fmt.Println("  export PLATFORM=\"slack\"")
		fmt.Println("  go run main.go \"Hello, World!\"")
		os.Exit(1)
	}

	message := os.Args[1]

	// Load configuration from environment variables
	config, err := loadConfig()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	fmt.Printf("Sending message to %s (Platform: %s)\n", config.UserID, config.Platform)
	fmt.Printf("Message: %s\n", message)

	// Send the message
	if err := sendMessage(config, message); err != nil {
		log.Fatalf("Failed to send message: %v", err)
	}
}
