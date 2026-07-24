package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/lucaslima/crypto-api/internal/puzzle"
)

type Handler struct {
	gen *puzzle.Generator
}

func New(gen *puzzle.Generator) *Handler {
	return &Handler{gen: gen}
}

type errorBody struct {
	Error string `json:"error"`
}

func (h *Handler) Handle(ctx context.Context, req Request) (Response, error) {
	switch req.RawPath {
	case "/puzzle":
		return h.handlePuzzle(ctx, req)
	case "/daily":
		return h.handleDaily(ctx)
	default:
		return jsonResponse(http.StatusNotFound, errorBody{"not found"})
	}
}

func (h *Handler) handlePuzzle(ctx context.Context, req Request) (Response, error) {
	difficulty := puzzle.Difficulty(req.QueryStringParameters["difficulty"])
	if difficulty == "" {
		difficulty = puzzle.Easy
	}
	theme := req.QueryStringParameters["theme"]
	if theme == "" {
		theme = "geral"
	}

	p, err := h.gen.Generate(ctx, difficulty, theme)
	if err != nil {
		return jsonResponse(http.StatusInternalServerError, errorBody{err.Error()})
	}
	return jsonResponse(http.StatusOK, p)
}

func (h *Handler) handleDaily(ctx context.Context) (Response, error) {
	p, err := h.gen.Daily(ctx)
	if err != nil {
		return jsonResponse(http.StatusInternalServerError, errorBody{err.Error()})
	}
	return jsonResponse(http.StatusOK, p)
}

func jsonResponse(status int, body any) (Response, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return Response{}, err
	}
	return Response{
		StatusCode: status,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(b),
		IsBase64Encoded: false,
	}, nil
}
