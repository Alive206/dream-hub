package ai

import (
	"errors"
	"strings"

	"men/backend/internal/types"
)

var (
	ErrImageGeneration = errors.New("image generation failed")
	ErrAnalysis        = errors.New("dream analysis failed")
)

type Service interface {
	GenerateImage(dreamContent string) (string, error)
	AnalyzeDream(dreamContent string, emotionTags, sceneTags []string) (types.DreamAnalysis, error)
}

type MockService struct{}

func NewMockService() *MockService {
	return &MockService{}
}

func (m *MockService) GenerateImage(dreamContent string) (string, error) {
	if strings.Contains(strings.ToLower(dreamContent), "fail-image") {
		return "", ErrImageGeneration
	}
	return "https://cdn.local/dream/generated.png", nil
}

func (m *MockService) AnalyzeDream(dreamContent string, emotionTags, sceneTags []string) (types.DreamAnalysis, error) {
	if strings.Contains(strings.ToLower(dreamContent), "fail-llm") {
		return types.DreamAnalysis{}, ErrAnalysis
	}

	symbols := append([]string{}, sceneTags...)
	if len(symbols) == 0 {
		symbols = []string{"unknown-symbol"}
	}
	emotions := append([]string{}, emotionTags...)
	if len(emotions) == 0 {
		emotions = []string{"neutral"}
	}

	return types.DreamAnalysis{
		Summary:  "This dream reflects unresolved emotions and recent life pressure.",
		Symbols:  symbols,
		Emotions: emotions,
		Advice:   "Take a short reflection break and write down recent emotional triggers.",
	}, nil
}
