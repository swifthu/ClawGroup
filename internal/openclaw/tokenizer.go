package openclaw

import (
	"errors"
	"fmt"
)

// ErrMessageTooLarge is returned when a message exceeds the token limit
var ErrMessageTooLarge = errors.New("message too large: exceeds 150000 tokens")

// MaxTokens is the maximum allowed tokens for a single message
const MaxTokens = 150000

// WarningTokens is the threshold for warning about large messages
const WarningTokens = 120000

// EstimateTokens estimates the number of tokens in a text string
// Using a simple approximation: 1 token ≈ 4 characters
func EstimateTokens(text string) int {
	return len(text) / 4
}

// SendWithProtection sends a message with token limit protection
func SendWithProtection(sessionKey, message string) error {
	tokens := EstimateTokens(message)
	if tokens > MaxTokens {
		return ErrMessageTooLarge
	}
	if tokens > WarningTokens {
		fmt.Printf("Warning: Message approaching token limit (tokens: %d)\n", tokens)
	}
	return sessions_send(sessionKey, message)
}