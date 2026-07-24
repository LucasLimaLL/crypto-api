package main

import (
	"context"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/lucaslima/crypto-api/internal/handler"
	"github.com/lucaslima/crypto-api/internal/puzzle"
)

func main() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	gen := puzzle.NewGenerator(apiKey)
	h := handler.New(gen)
	lambda.Start(func(ctx context.Context, req handler.Request) (handler.Response, error) {
		return h.Handle(ctx, req)
	})
}
