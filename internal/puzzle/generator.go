package puzzle

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type Generator struct {
	client anthropic.Client
}

func NewGenerator(apiKey string) *Generator {
	return &Generator{
		client: anthropic.NewClient(option.WithAPIKey(apiKey)),
	}
}

func (g *Generator) Generate(ctx context.Context, difficulty Difficulty, theme string) (Puzzle, error) {
	wordCount := map[Difficulty]string{
		Easy:   "6 to 8",
		Medium: "10 to 14",
		Hard:   "16 to 20",
	}[difficulty]

	prompt := fmt.Sprintf(
		"Generate a short Portuguese phrase or sentence related to the theme \"%s\". "+
			"The phrase must have exactly %s words, use only common Portuguese words, "+
			"and contain no numbers, punctuation, or accented characters. "+
			"Reply with only the phrase, nothing else.",
		theme, wordCount,
	)

	msg, err := g.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     "claude-haiku-4-5-20251001",
		MaxTokens: 100,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return Puzzle{}, fmt.Errorf("llm: %w", err)
	}

	plain := strings.TrimSpace(msg.Content[0].Text)
	plain = strings.ToUpper(plain)

	seed := time.Now().UnixNano() + rand.Int64()
	return Encode(plain, seed, difficulty, theme), nil
}

func (g *Generator) Daily(ctx context.Context) (Puzzle, error) {
	today := time.Now().UTC().Format("2006-01-02")
	seed := int64(0)
	for _, c := range today {
		seed = seed*31 + int64(c)
	}

	prompt := "Generate a short Portuguese motivational phrase with exactly 8 words, " +
		"using only common words, no numbers, no punctuation, no accented characters. " +
		"Reply with only the phrase."

	msg, err := g.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     "claude-haiku-4-5-20251001",
		MaxTokens: 100,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return Puzzle{}, fmt.Errorf("llm daily: %w", err)
	}

	plain := strings.TrimSpace(msg.Content[0].Text)
	plain = strings.ToUpper(plain)

	return Encode(plain, seed, Medium, "diario"), nil
}
