package v1

import (
	"context"
	"errors"
	"github.com/neurlang/openai_apikey_proxy/helpers"
	"github.com/neurlang/openai_apikey_proxy/helpers/log"
	repo "github.com/neurlang/openai_apikey_proxy/repo/v1"
	"net/http"
	"encoding/json"
	"bytes"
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
var ErrorAvoidedBilling = errors.New("avoided_billing")

func (s *OpenAIProxyService) Proxy(ctx context.Context, token, path string, body []byte) ([]byte, error) {
	if token == "" {
		return nil, &helpers.HttpError{StatusCode: http.StatusBadRequest, Err: ErrorNoToken}
	}
	if !s.validator.IsValid(token) {
		return nil, &helpers.HttpError{StatusCode: http.StatusUnauthorized, Err: ErrorBadToken}
	}
	b, err := s.billing.Begin(token)
	if err != nil {
		log.Error0(err)
		return nil, &helpers.HttpError{StatusCode: http.StatusInternalServerError, Err: err}
	}
	if path != "/v1/models" {
		defer b.EndBilling()
	}
	// fix body to be billing
	{
		parsed, _ := helpers.ParseJson[map[string]json.RawMessage](body)
		if string(parsed["stream"]) == "true" {
			parsed["stream_options"] = json.RawMessage(`{"include_usage": true}`)
			body = log.Error1(helpers.SerializeJson(parsed))
		}
	}

	res, err := s.repo.Forward(ctx, path, body)
	if err != nil {
		return nil, &helpers.HttpError{StatusCode: http.StatusBadGateway, Err: err}
	}

	log.Now().Infof("path: %s", string(path))
	log.Now().Debugf("raw req: %s", string(body))
	log.Now().Debugf("raw response: %s", string(res))
	if bytes.HasPrefix(res, []byte("data: ")) {
		// SSE stream — iterate lines, find usage in last data chunk before [DONE]
		for _, line := range bytes.Split(res, []byte("\n\n")) {
			if bytes.HasPrefix(line, []byte("data: ")) {
				payload := bytes.TrimPrefix(line, []byte("data: "))
				if string(payload) != "[DONE]" {
					chunk, _ := helpers.ParseJson[map[string]any]([]byte(payload))
					if usage, ok := chunk["usage"].(map[string]any); ok {
						if total, ok := usage["total_tokens"].(float64); ok {
							b.SetTokens(uint64(total))
						}
					}
				}
			}
		}
	} else {
		// Regular non-streaming JSON
		parsed, _ := helpers.ParseJson[map[string]any](res)
		if usage, ok := parsed["usage"].(map[string]any); ok {
			if total, ok := usage["total_tokens"].(float64); ok {
				b.SetTokens(uint64(total))
			}
		}
	}
	if path != "/v1/models" && b.AvoidedBilling() {
		return nil, &helpers.HttpError{StatusCode: http.StatusPaymentRequired, Err: ErrorAvoidedBilling}
	}
	return res, nil
}

func NewOpenAIProxyService(di *DependencyInjection) *OpenAIProxyService {
	repoVal := Ptr(MustNeed[repo.OpenaiProxyRepository](di, repo.NewOpenAIProxyRepository))
	validatorVal := Ptr(MustNeed[repo.ValidateTokenRepository](di, repo.NewValidateTokenRepository))
	billingVal := Ptr(MustNeed[repo.BillingTokenRepository](di, repo.NewBillingTokenRepository))
	return &OpenAIProxyService{repo: repoVal, validator: validatorVal, billing: billingVal}
}
