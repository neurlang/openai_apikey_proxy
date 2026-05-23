package v1

import (
	"context"
	"github.com/neurlang/openai_apikey_proxy/repo/interfaces"
	repo "github.com/neurlang/openai_apikey_proxy/repo/v1"
)

type IOpenAIProxyService interface {
	Proxy(ctx context.Context, path string, body []byte) ([]byte, error)
}

type openaiProxyService struct {
	repo repo.IOpenAIProxyRepository
}

func NewOpenAIProxyService(backend interfaces.Backend) IOpenAIProxyService {
	return &openaiProxyService{
		repo: repo.NewOpenAIProxyRepository(backend),
	}
}

func (s *openaiProxyService) Proxy(ctx context.Context, path string, body []byte) ([]byte, error) {
	return s.repo.Forward(ctx, path, body)
}
