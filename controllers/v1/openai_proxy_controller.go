package v1

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/neurlang/openai_apikey_proxy/helpers"
	"github.com/neurlang/openai_apikey_proxy/repo/interfaces"
	"github.com/neurlang/openai_apikey_proxy/helpers/log"
	services "github.com/neurlang/openai_apikey_proxy/services/v1"
	"net/http"
	"strings"
)
import . "github.com/martinarisk/di/dependency_injection"
import . "github.com/neurlang/openai_apikey_proxy/controllers"

func init() {
	AllControllers[""] = &OpenAIProxyController{}
}

type OpenAIProxyController struct {
	svc services.IOpenAIProxyService
	pre *string
}

func (c *OpenAIProxyController) BackendType() ControllerBackendType {
	return MainController
}

func (c *OpenAIProxyController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body []byte
	if r.Body != nil {
		var buf bytes.Buffer
		_, err := buf.ReadFrom(r.Body)
		if err != nil {
			log.Error0(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		body = buf.Bytes()
	}

	var req map[string]any
	if len(body) > 0 {
		req, _ = helpers.ParseJson[map[string]any](body)
	}

	log.Now().Debugf("OpenAI request: %s %s %v", r.Method, r.URL.Path, req)

	// I like this
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer " + *c.pre)

	res, err := c.svc.Proxy(r.Context(), token, r.URL.Path, body)
	if err != nil {
		log.Error0(err)
		var httpErr *helpers.HttpError
		status := http.StatusInternalServerError
		if errors.As(err, &httpErr) {
			status = httpErr.StatusCode
		}
		w.WriteHeader(status)
		fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
		return
	}

	if res[0] == 'd' {
		w.Header().Set("Content-Type", "text/event-stream")
	} else {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func (c *OpenAIProxyController) PathMatchType() PathMatchType {
	return PrefixMatch
}

func (c *OpenAIProxyController) Init(di *DependencyInjection) {
	svc := Ptr(MustNeed[services.OpenAIProxyService](di, services.NewOpenAIProxyService))
	pfx := MustAny[interfaces.TokenPrefix](di)
	c.svc = svc
	c.pre = Ptr(pfx.GetTokenPrefix())
	di.Add(c)
}
