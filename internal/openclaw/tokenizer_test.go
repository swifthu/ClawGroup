package openclaw

import (
	"testing"
)

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected int
	}{
		{"empty string", "", 0},
		{"short text", "hello world", 2},
		{"4 chars per token", "12345678", 2},
		{"typical sentence", "The quick brown fox jumps over the lazy dog", 10},  // 43 chars / 4 = 10
		{"long text", "Lorem ipsum dolor sit amet, consectetur adipiscing elit. " +
			"Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.", 30},  // 121 chars / 4 = 30
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EstimateTokens(tt.text)
			if got != tt.expected {
				t.Errorf("EstimateTokens(%q) = %d, want %d", tt.text, got, tt.expected)
			}
		})
	}
}

func TestSendWithProtection(t *testing.T) {
	tests := []struct {
		name      string
		message   string
		wantError bool
		errType   error
	}{
		{"short message", "hello world", false, nil},
		{"normal message", "This is a normal task description.", false, nil},
		{"empty message", "", false, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SendWithProtection("test_session", tt.message)
			if (err != nil) != tt.wantError {
				t.Errorf("SendWithProtection() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestMaxTokenLimit(t *testing.T) {
	// Create a message that exceeds MaxTokens (>150000 tokens)
	// Need > 600000 chars to get > 150000 tokens (600001/4 = 150000, so use 600005 for 150001)
	largeText := make([]byte, 600005)
	for i := range largeText {
		largeText[i] = 'a'
	}

	err := SendWithProtection("test_session", string(largeText))
	if err != ErrMessageTooLarge {
		t.Errorf("SendWithProtection() with oversized message = %v, want %v", err, ErrMessageTooLarge)
	}
}

func TestWarningThreshold(t *testing.T) {
	// Create a message approaching but not exceeding the warning threshold
	// WarningTokens = 120000 tokens = 480000 chars
	// We want to be between WarningTokens and MaxTokens
	approachingText := make([]byte, 500000)
	for i := range approachingText {
		approachingText[i] = 'a'
	}

	// This should NOT error, but will log a warning
	err := SendWithProtection("test_session", string(approachingText))
	if err != nil {
		t.Errorf("SendWithProtection() approaching threshold error = %v, want nil", err)
	}
}
