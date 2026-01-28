package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"

	// "mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	// "strings"
	"time"
)

// Реализация для Stable Diffusion WebUI API
type StableDiffusionAPI struct {
	BaseURL   string
	Client    *http.Client
	UploadDir string
}

type SDAPIPayload struct {
	Prompt         string  `json:"prompt"`
	NegativePrompt string  `json:"negative_prompt,omitempty"`
	Steps          int     `json:"steps,omitempty"`
	Width          int     `json:"width,omitempty"`
	Height         int     `json:"height,omitempty"`
	CFGScale       float64 `json:"cfg_scale,omitempty"`
	SamplerIndex   string  `json:"sampler_index,omitempty"`
	Seed           int64   `json:"seed,omitempty"`
	BatchSize      int     `json:"batch_size,omitempty"`
}

type SDAPIResponse struct {
	Images []string `json:"images"`
	Info   string   `json:"info"`
}

type GenerationInfo struct {
	Seed int64 `json:"seed"`
}

func NewStableDiffusionAPI(baseURL, uploadDir string) *StableDiffusionAPI {
	// Создаем директорию для загрузок
	os.MkdirAll(uploadDir, 0755)

	return &StableDiffusionAPI{
		BaseURL:   baseURL,
		Client:    &http.Client{Timeout: 300 * time.Second},
		UploadDir: uploadDir,
	}
}

func (sda *StableDiffusionAPI) Generate(ctx context.Context, opts GenerationOptions) (*ImageResult, error) {
	// Улучшаем промпт
	enhancedPrompt := sda.enhancePrompt(opts)

	payload := SDAPIPayload{
		Prompt:         enhancedPrompt,
		NegativePrompt: opts.NegativePrompt,
		Steps:          opts.Steps,
		Width:          opts.Width,
		Height:         opts.Height,
		CFGScale:       opts.CFGScale,
		SamplerIndex:   "Euler a",
		Seed:           -1, // Случайный сид
		BatchSize:      1,
	}

	// Конвертируем в JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Создаем запрос
	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/sdapi/v1/txt2img", sda.BaseURL),
		bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Отправляем запрос
	resp, err := sda.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s, body: %s", resp.Status, string(body))
	}

	// Читаем ответ
	var apiResp SDAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(apiResp.Images) == 0 {
		return nil, ErrGenerationFailed
	}

	// Декодируем base64 изображение
	imgData, err := base64.StdEncoding.DecodeString(apiResp.Images[0])
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// Сохраняем изображение
	filename := fmt.Sprintf("%d_%s.png", time.Now().Unix(), opts.GarmentType)
	filepath := filepath.Join(sda.UploadDir, filename)

	if err := os.WriteFile(filepath, imgData, 0644); err != nil {
		return nil, fmt.Errorf("failed to save image: %w", err)
	}

	// Парсим информацию о генерации
	var genInfo GenerationInfo
	if err := json.Unmarshal([]byte(apiResp.Info), &genInfo); err == nil {
		// Используем полученный seed
	}

	return &ImageResult{
		ImageURL:    fmt.Sprintf("/generated/%s", filename),
		Prompt:      enhancedPrompt,
		Style:       opts.Style,
		GarmentType: opts.GarmentType,
		Seed:        genInfo.Seed,
	}, nil
}

func (sda *StableDiffusionAPI) enhancePrompt(opts GenerationOptions) string {
	basePrompt := opts.Prompt

	// Добавляем ключевые слова по стилю
	switch opts.Style {
	case "realistic":
		basePrompt += ", photorealistic, 8k, detailed, professional photo"
	case "anime":
		basePrompt += ", anime style, vibrant colors, cel shading, Japanese animation"
	case "sketch":
		basePrompt += ", pencil sketch, line drawing, monochrome, artistic"
	case "watercolor":
		basePrompt += ", watercolor painting, brush strokes, artistic, painting"
	}

	// Добавляем ключевые слова по типу одежды
	switch opts.GarmentType {
	case "t-shirt":
		basePrompt += ", t-shirt design, cotton fabric, front view, clean background"
	case "hoodie":
		basePrompt += ", hoodie design, streetwear, modern fashion, comfortable"
	case "dress":
		basePrompt += ", dress design, fashion design, elegant, beautiful"
	case "shoes":
		basePrompt += ", shoes design, sneakers, footwear, sporty"
	}

	return basePrompt + ", high quality, detailed, fashion design, clothing customization"
}
