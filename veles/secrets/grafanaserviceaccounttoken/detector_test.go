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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/osv-scalibr/veles"
	"github.com/google/osv-scalibr/veles/velestest"
)

// validSAToken is a syntactically valid glsa_ token (prefix + 30 chars).
var validSAToken = "glsa_" + strings.Repeat("a", 30)

func TestDetectorAcceptance(t *testing.T) {
	velestest.AcceptDetector(
		t,
		NewDetector(),
		validSAToken,
		ServiceAccountToken{Token: validSAToken},
	)
}

func TestDetector(t *testing.T) {
	engine, err := veles.NewDetectionEngine([]veles.Detector{NewDetector()})
	if err != nil {
		t.Fatal(err)
	}

	short := "glsa_" + strings.Repeat("b", 29)

	cases := []struct {
		name  string
		input string
		want  []veles.Secret
	}{
		{
			name:  "token",
			input: validSAToken,
			want:  []veles.Secret{ServiceAccountToken{Token: validSAToken}},
		},
		{
			name:  "token_in_env",
			input: `TOKEN="` + validSAToken + `"`,
			want:  []veles.Secret{ServiceAccountToken{Token: validSAToken}},
		},
		{
			name:  "too_short",
			input: short,
			want:  nil,
		},
		{
			name:  "glc_not_glsa",
			input: "glc_" + strings.Repeat("A", 110),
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
