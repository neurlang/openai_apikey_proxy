package v1

import (
	"bytes"
	"context"
	"github.com/neurlang/openai_apikey_proxy/repo/interfaces"
	"io"
	"net/http"
	"strings"
	"time"
)

type IOpenAIProxyRepository interface {
	Forward(ctx context.Context, path string, body []byte) ([]byte, error)
}

type openaiProxyRepository struct {
	backend interfaces.Backend
	client  *http.Client
}

func NewOpenAIProxyRepository(backend interfaces.Backend) IOpenAIProxyRepository {
	return &openaiProxyRepository{
		backend: backend,
		client: &http.Client{
			Timeout: 3000 * time.Second,
		},
	}
}

func (r *openaiProxyRepository) Forward(ctx context.Context, path string, body []byte) ([]byte, error) {
	backendURL := strings.TrimRight(r.backend.GetBackend(), "/")
	url := backendURL + path

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}
