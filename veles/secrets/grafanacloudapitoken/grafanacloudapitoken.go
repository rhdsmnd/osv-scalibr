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

// Package grafanacloudapitoken contains Veles Secret types and detectors for
// Grafana Cloud API tokens (prefix glc_).
package grafanacloudapitoken

// CloudAPIToken is a Veles Secret holding a Grafana Cloud API access policy token.
type CloudAPIToken struct {
	Token string
}
