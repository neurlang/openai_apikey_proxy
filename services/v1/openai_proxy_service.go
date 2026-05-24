package v1

import (
	"context"
	repo "github.com/neurlang/openai_apikey_proxy/repo/v1"
	"github.com/neurlang/openai_apikey_proxy/helpers/log"
	"errors"
)
import . "github.com/martinarisk/di/dependency_injection"

type IOpenAIProxyService interface {
	Proxy(ctx context.Context, token, path string, body []byte) ([]byte, error)
}

type OpenAIProxyService struct {
	repo      repo.IOpenAIProxyRepository
	validator repo.IValidateTokenRepository
	billing   repo.IBillingTokenRepository
}

var ErrorNoToken = errors.New("no_token")
var ErrorBadToken = errors.New("bad_token")

func (s *OpenAIProxyService) Proxy(ctx context.Context, token, path string, body []byte) ([]byte, error) {
	if token != "" {
		if !s.validator.IsValid(token) {
			return nil, ErrorBadToken
		}
	} else {
		return nil, ErrorNoToken
	}
	b := log.Error1(s.billing.Begin(token))
	defer b.EndBilling()
	return s.repo.Forward(ctx, path, body)
}

func NewOpenAIProxyService(di *DependencyInjection) *OpenAIProxyService {
	repoVal := Ptr(MustNeed[repo.OpenaiProxyRepository](di, repo.NewOpenAIProxyRepository))
	validatorVal := Ptr(MustNeed[repo.ValidateTokenRepository](di, repo.NewValidateTokenRepository))
	billingVal := Ptr(MustNeed[repo.BillingTokenRepository](di, repo.NewBillingTokenRepository))
	return &OpenAIProxyService{repo: repoVal, validator: validatorVal, billing: billingVal}
}
