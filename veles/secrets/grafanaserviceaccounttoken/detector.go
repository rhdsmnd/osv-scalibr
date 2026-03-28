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
	"regexp"

	"github.com/google/osv-scalibr/veles"
	"github.com/google/osv-scalibr/veles/secrets/common/simpletoken"
)

// maxTokenLength bounds matches (prefix + payload).
const maxTokenLength = 120

// keyRe matches Grafana service account tokens (glsa_).
// See https://grafana.com/blog/new-in-grafana-9-1-service-accounts-are-now-ga/
var keyRe = regexp.MustCompile(`glsa_[A-Za-z0-9_-]{30,50}`)

// NewDetector returns a detector for Grafana service account tokens (glsa_).
func NewDetector() veles.Detector {
	return simpletoken.Detector{
		MaxLen: maxTokenLength,
		Re:     keyRe,
		FromMatch: func(b []byte) (veles.Secret, bool) {
			return ServiceAccountToken{Token: string(b)}, true
		},
	}
}
