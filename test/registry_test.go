package test

import (
	"clawgroup/internal/registry"
	"testing"
)

func TestParseSOULMD(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name: "basic capabilities",
			content: `# SOUL.md

## Capabilities
- skill: code_review
- skill: bug_fix
- skill: documentation

## Metadata
- version: 1.0
- maintained_by: agent-1
`,
			expected: []string{"code_review", "bug_fix", "documentation"},
		},
		{
			name: "capabilities with extra whitespace",
			content: `# SOUL.md

## Capabilities
- skill:   code_review
- skill: bug_fix

## Metadata
- version: 1.0
`,
			expected: []string{"code_review", "bug_fix"},
		},
		{
			name: "no capabilities section",
			content: `# SOUL.md

## Metadata
- version: 1.0
`,
			expected: []string{"general-purpose"},
		},
		{
			name: "empty capabilities",
			content: `# SOUL.md

## Capabilities

## Metadata
- version: 1.0
`,
			expected: []string{"general-purpose"},
		},
		{
			name: "mixed content",
			content: `# SOUL.md

## Capabilities
- skill: code_review

## Metadata
- version: 1.0

## Other Section
- skill: should_ignore
`,
			expected: []string{"code_review"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := registry.ParseSOULMD(tt.content)
			if len(result) != len(tt.expected) {
				t.Errorf("ParseSOULMD() got %d capabilities, want %d", len(result), len(tt.expected))
				return
			}
			for i, cap := range result {
				if cap != tt.expected[i] {
					t.Errorf("ParseSOULMD() got[%d] = %q, want %q", i, cap, tt.expected[i])
				}
			}
		})
	}
}

func TestDefaultCapabilities(t *testing.T) {
	content := `# SOUL.md

## Metadata
- version: 1.0
`
	result := registry.ParseSOULMD(content)
	if len(result) != 1 || result[0] != "general-purpose" {
		t.Errorf("ParseSOULMD() with no capabilities should return DefaultCapabilities, got %v", result)
	}
}
