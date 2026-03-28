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

package grafanaserviceaccounttoken_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/osv-scalibr/veles"
	"github.com/google/osv-scalibr/veles/secrets/grafanaserviceaccounttoken"
)

var saTestToken = "glsa_" + strings.Repeat("x", 30)

func mockGrafanaStackServer(t *testing.T, wantToken string, statusCode int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/user" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		want := "Bearer " + wantToken
		if r.Header.Get("Authorization") != want {
			t.Errorf("Authorization: want %q got %q", want, r.Header.Get("Authorization"))
		}
		w.WriteHeader(statusCode)
	}))
}

func TestValidator(t *testing.T) {
	cases := []struct {
		name       string
		statusCode int
		want       veles.ValidationStatus
		wantErr    error
	}{
		{name: "valid", statusCode: http.StatusOK, want: veles.ValidationValid},
		{name: "invalid", statusCode: http.StatusUnauthorized, want: veles.ValidationInvalid},
		{name: "rate_limited", statusCode: http.StatusTooManyRequests, want: veles.ValidationValid},
		{name: "unexpected", statusCode: http.StatusBadGateway, want: veles.ValidationFailed, wantErr: cmpopts.AnyError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := mockGrafanaStackServer(t, saTestToken, tc.statusCode)
			defer srv.Close()

			t.Setenv(grafanaserviceaccounttoken.EnvStackURL, srv.URL)

			v := grafanaserviceaccounttoken.NewValidator()
			v.HTTPC = srv.Client()

			got, err := v.Validate(t.Context(), grafanaserviceaccounttoken.ServiceAccountToken{Token: saTestToken})
			if diff := cmp.Diff(tc.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Validate() error (%s)", diff)
			}
			if got != tc.want {
				t.Errorf("Validate() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestValidatorMissingStackURL(t *testing.T) {
	t.Setenv(grafanaserviceaccounttoken.EnvStackURL, "")

	v := grafanaserviceaccounttoken.NewValidator()
	got, err := v.Validate(t.Context(), grafanaserviceaccounttoken.ServiceAccountToken{Token: saTestToken})
	if err == nil {
		t.Fatal("expected error when GRAFANA_STACK_URL is unset")
	}
	if got != veles.ValidationFailed {
		t.Errorf("got status %v, want ValidationFailed", got)
	}
}
