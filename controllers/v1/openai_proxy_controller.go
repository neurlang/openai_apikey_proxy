package v1

import (
	"bytes"
	"github.com/neurlang/openai_apikey_proxy/helpers"
	"github.com/neurlang/openai_apikey_proxy/helpers/log"
	"github.com/neurlang/openai_apikey_proxy/repo/interfaces"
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
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token != "" {
		log.Field("token", token).Infof("OpenAI request user: %s", token)
	}


	res, err := c.svc.Proxy(r.Context(), r.URL.Path, body)
	if err != nil {
		log.Error0(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func (c *OpenAIProxyController) PathMatchType() PathMatchType {
	return PrefixMatch
}

func (c *OpenAIProxyController) Init(di *DependencyInjection) {
	backend := MustAny[interfaces.Backend](di)
	svc := services.NewOpenAIProxyService(backend)
	c.svc = svc

	var userAccountMap interfaces.UserAccounts
	err := Any[interfaces.UserAccounts](di, &userAccountMap)
	if err == nil {
		for name, token := range userAccountMap.GetUserAccounts() {
			log.Field("token", token).Infof("User account: %s", name)
		}
	}

	di.Add(c)
}
