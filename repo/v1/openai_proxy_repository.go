package v1

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"time"
	"github.com/neurlang/openai_apikey_proxy/repo/interfaces"
)
import . "github.com/martinarisk/di/dependency_injection"

type IOpenAIProxyRepository interface {
	Forward(ctx context.Context, path string, body []byte) ([]byte, error)
}

type OpenaiProxyRepository struct {
	client  *http.Client
	url     *string
}


func (r *OpenaiProxyRepository) Forward(ctx context.Context, path string, body []byte) ([]byte, error) {
	backendURL := *(r.url)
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

func NewOpenAIProxyRepository(di *DependencyInjection) *OpenaiProxyRepository {
	conf := MustAny[interfaces.Backend](di)
	return &OpenaiProxyRepository{
		url: Ptr(strings.TrimRight(conf.GetBackend(), "/")),
		client: &http.Client{
			Timeout: 3000 * time.Second,
		},
	}
}

var _ = (IOpenAIProxyRepository)(Ptr(OpenaiProxyRepository{}))
