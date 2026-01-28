package ai

import (
	"context"
	"errors"
)

var (
	ErrPromptTooLong     = errors.New("prompt is too long")
	ErrInvalidStyle      = errors.New("invalid style")
	ErrGenerationFailed  = errors.New("generation failed")
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
)

type GenerationOptions struct {
	Prompt         string
	NegativePrompt string
	Style          string
	GarmentType    string
	Width          int
	Height         int
	Steps          int
	CFGScale       float64
}

type ImageResult struct {
	ImageURL    string
	Prompt      string
	Style       string
	GarmentType string
	Seed        int64
}

type Generator interface {
	Generate(ctx context.Context, opts GenerationOptions) (*ImageResult, error)
	ValidatePrompt(prompt string) error
	GetAvailableStyles() []string
	GetAvailableGarments() []string
}
