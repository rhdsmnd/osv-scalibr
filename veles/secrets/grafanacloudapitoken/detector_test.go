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

package grafanacloudapitoken

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/osv-scalibr/veles"
	"github.com/google/osv-scalibr/veles/velestest"
)

// validToken is a syntactically valid glc_ token (prefix + 110 base64-like chars).
var validToken = "glc_" + strings.Repeat("A", 110)

func TestDetectorAcceptance(t *testing.T) {
	velestest.AcceptDetector(
		t,
		NewDetector(),
		validToken,
		CloudAPIToken{Token: validToken},
	)
}

func TestDetector(t *testing.T) {
	engine, err := veles.NewDetectionEngine([]veles.Detector{NewDetector()})
	if err != nil {
		t.Fatal(err)
	}

	shortPayload := "glc_" + strings.Repeat("B", 109)

	cases := []struct {
		name  string
		input string
		want  []veles.Secret
	}{
		{
			name:  "token",
			input: validToken,
			want:  []veles.Secret{CloudAPIToken{Token: validToken}},
		},
		{
			name:  "token_in_config",
			input: "GRAFANA_CLOUD_TOKEN=" + validToken,
			want:  []veles.Secret{CloudAPIToken{Token: validToken}},
		},
		{
			name:  "too_short_payload",
			input: shortPayload,
			want:  nil,
		},
		{
			name:  "not_glc",
			input: "glsa_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			want:  nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.Detect(t.Context(), strings.NewReader(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Detect() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
