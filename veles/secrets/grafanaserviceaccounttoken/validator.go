// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package grafanaserviceaccounttoken

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	sv "github.com/google/osv-scalibr/veles/secrets/common/simplevalidate"
)

// EnvStackURL is the environment variable holding a single Grafana stack base URL
// (e.g. https://myorg.grafana.net).
const EnvStackURL = "GRAFANA_STACK_URL"

// EnvStackURLs is an optional comma-separated list of stack base URLs to try in order
// when validating (e.g. https://a.grafana.net,https://b.grafana.net). If set, it takes
// precedence over GRAFANA_STACK_URL.
const EnvStackURLs = "GRAFANA_STACK_URLS"

const validationTimeout = 10 * time.Second

// NewValidator validates Grafana service account tokens against the stack's
// Grafana HTTP API (GET /api/user). Set GRAFANA_STACK_URL or GRAFANA_STACK_URLS
// so the validator knows which stack(s) to query.
func NewValidator() *sv.Validator[ServiceAccountToken] {
	return &sv.Validator[ServiceAccountToken]{
		EndpointsFunc: endpointsForStack,
		HTTPMethod:    http.MethodGet,
		HTTPHeaders: func(t ServiceAccountToken) map[string]string {
			return map[string]string{"Authorization": "Bearer " + t.Token}
		},
		ValidResponseCodes:   []int{http.StatusOK, http.StatusTooManyRequests},
		InvalidResponseCodes: []int{http.StatusUnauthorized},
		HTTPC: &http.Client{
			Timeout: validationTimeout,
		},
	}
}

func endpointsForStack(_ ServiceAccountToken) ([]string, error) {
	var bases []string
	if multi := strings.TrimSpace(os.Getenv(EnvStackURLs)); multi != "" {
		for _, raw := range strings.Split(multi, ",") {
			raw = strings.TrimSpace(raw)
			if raw != "" {
				bases = append(bases, raw)
			}
		}
	} else if single := strings.TrimSpace(os.Getenv(EnvStackURL)); single != "" {
		bases = []string{single}
	}
	if len(bases) == 0 {
		return nil, errors.New("set " + EnvStackURL + " or " + EnvStackURLs +
			" to your Grafana stack base URL(s), e.g. https://myorg.grafana.net")
	}
	eps := make([]string, len(bases))
	for i, b := range bases {
		eps[i] = strings.TrimSuffix(b, "/") + "/api/user"
	}
	return eps, nil
}
