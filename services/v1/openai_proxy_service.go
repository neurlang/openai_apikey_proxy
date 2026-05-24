package v1

import (
	"context"
	repo "github.com/neurlang/openai_apikey_proxy/repo/v1"
)
import . "github.com/martinarisk/di/dependency_injection"

type IOpenAIProxyService interface {
	Proxy(ctx context.Context, path string, body []byte) ([]byte, error)
}

type OpenAIProxyService struct {
	repo      repo.IOpenAIProxyRepository
	validator repo.IValidateTokenRepository
}


func (s *OpenAIProxyService) Proxy(ctx context.Context, path string, body []byte) ([]byte, error) {
	return s.repo.Forward(ctx, path, body)
}

func NewOpenAIProxyService(di *DependencyInjection) *OpenAIProxyService {
	repoVal := Ptr(MustNeed[repo.OpenaiProxyRepository](di, repo.NewOpenAIProxyRepository))
	validatorVal := Ptr(MustNeed[repo.ValidateTokenRepository](di, repo.NewValidateTokenRepository))
	return &OpenAIProxyService{repo: repoVal, validator: validatorVal}
}
