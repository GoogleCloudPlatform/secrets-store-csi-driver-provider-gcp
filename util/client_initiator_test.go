// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package util

import (
	"context"
	"fmt"
	"testing"

	parametermanager "cloud.google.com/go/parametermanager/apiv1"
	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/vars"

	"google.golang.org/api/option"
)

func TestGetRegionalSecretManagerClient(t *testing.T) {
	endpointOptionTypeString := fmt.Sprintf("%T", option.WithEndpoint(""))
	ctx := context.Background()
	baseOpts := []option.ClientOption{option.WithoutAuthentication()}

	tests := []struct {
		name          string
		region        string
		clientOptions []option.ClientOption
		wantNil       bool
		wantEndpoint  string
		newClientErr  error
	}{
		{
			name:          "valid region",
			region:        "us-central1",
			clientOptions: baseOpts,
			wantNil:       false,
			wantEndpoint:  "secretmanager.us-central1.rep.googleapis.com:443",
			newClientErr:  nil,
		},
		{
			name:          "another valid region",
			region:        "europe-west1",
			clientOptions: baseOpts,
			wantNil:       false,
			wantEndpoint:  "secretmanager.europe-west1.rep.googleapis.com:443",
			newClientErr:  nil,
		},
		{
			name:          "new client returns error",
			region:        "us-east1",
			clientOptions: baseOpts,
			wantNil:       true,
			wantEndpoint:  "secretmanager.us-east1.rep.googleapis.com:443",
			newClientErr:  fmt.Errorf("simulated NewClient error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalNewSMClientFunc := newSMRegionalClientFunc
			defer func() { newSMRegionalClientFunc = originalNewSMClientFunc }()

			var capturedEndpoint string
			newSMRegionalClientFunc = func(ctx context.Context, opts ...option.ClientOption) (*secretmanager.Client, error) {
				if tt.newClientErr != nil {
					return nil, tt.newClientErr
				}
				for _, opt := range opts {
					if fmt.Sprintf("%T", opt) == endpointOptionTypeString {
						capturedEndpoint = fmt.Sprintf("%v", opt)
						break
					}
				}
				return secretmanager.NewClient(ctx, option.WithoutAuthentication(), option.WithEndpoint("localhost:1"))
			}

			client := GetRegionalSecretManagerClient(ctx, tt.region, tt.clientOptions)
			if tt.wantNil {
				if client != nil {
					t.Errorf("GetRegionalSecretManagerClient() with region '%s' = non-nil, want nil", tt.region)
					client.Close() // Attempt to close if unexpectedly non-nil
				}
				// If newClientErr was set and wantNil is true, this is the expected path.
				// No further checks on endpoint needed.
				return
			}

			// If wantNil is false, we expect a non-nil client.
			if client == nil {
				t.Fatalf("GetRegionalSecretManagerClient() with region '%s' = nil, want non-nil client. Mock NewClient error: %v", tt.region, tt.newClientErr)
			}

			// Client is not nil here, so deferring Close is safe.
			defer func() {
				if err := client.Close(); err != nil {
					t.Logf("Error closing client for region '%s': %v", tt.region, err)
				}
			}()

			if capturedEndpoint != tt.wantEndpoint {
				t.Errorf("GetRegionalSecretManagerClient() with region '%s' called NewClient with endpoint '%s', want '%s'", tt.region, capturedEndpoint, tt.wantEndpoint)
			}
		})
	}
}

func TestGetRegionalSecretManagerClientTPCUniverse(t *testing.T) {
	t.Cleanup(func() {
		vars.SetUniverseDomain(vars.DefaultUniverseDomain)
	})
	vars.SetUniverseDomain("apis-tpczero.goog")

	endpointOptionTypeString := fmt.Sprintf("%T", option.WithEndpoint(""))
	ctx := context.Background()
	baseOpts := []option.ClientOption{option.WithoutAuthentication()}

	originalNewSMRESTClientFunc := newSMRegionalRESTClientFunc
	defer func() { newSMRegionalRESTClientFunc = originalNewSMRESTClientFunc }()

	var capturedEndpoint string
	var restCalled bool
	newSMRegionalRESTClientFunc = func(ctx context.Context, opts ...option.ClientOption) (*secretmanager.Client, error) {
		restCalled = true
		for _, opt := range opts {
			if fmt.Sprintf("%T", opt) == endpointOptionTypeString {
				capturedEndpoint = fmt.Sprintf("%v", opt)
			}
		}
		return secretmanager.NewRESTClient(ctx, option.WithoutAuthentication(), option.WithEndpoint("http://localhost:1"))
	}

	client := GetRegionalSecretManagerClient(ctx, "u-us-prp1", baseOpts)
	if client == nil {
		t.Fatalf("GetRegionalSecretManagerClient() in TPC returned nil, want non-nil")
	}
	defer client.Close()

	if !restCalled {
		t.Errorf("GetRegionalSecretManagerClient() in TPC did not call NewRESTClient")
	}
	wantEndpoint := "secretmanager.apis-tpczero.goog:443"
	if capturedEndpoint != wantEndpoint {
		t.Errorf("GetRegionalSecretManagerClient() in TPC endpoint = %q, want %q", capturedEndpoint, wantEndpoint)
	}
}

func TestGetRegionalParameterManagerClient(t *testing.T) {
	// Determine the type string for an endpoint option.
	endpointOptionTypeString := fmt.Sprintf("%T", option.WithEndpoint(""))
	ctx := context.Background()
	baseOpts := []option.ClientOption{option.WithoutAuthentication()}

	tests := []struct {
		name          string
		region        string
		clientOptions []option.ClientOption
		wantNil       bool
		wantEndpoint  string
		newClientErr  error
	}{
		{
			name:          "valid region",
			region:        "europe-west3",
			clientOptions: baseOpts,
			wantNil:       false,
			wantEndpoint:  "parametermanager.europe-west3.rep.googleapis.com:443",
			newClientErr:  nil,
		},
		{
			name:          "another valid region",
			region:        "us-east7",
			clientOptions: baseOpts,
			wantNil:       false,
			wantEndpoint:  "parametermanager.us-east7.rep.googleapis.com:443",
			newClientErr:  nil,
		},
		{
			name:          "new client returns error",
			region:        "asia-south1",
			clientOptions: baseOpts,
			wantNil:       true,
			wantEndpoint:  "parametermanager.asia-south1.rep.googleapis.com:443",
			newClientErr:  fmt.Errorf("simulated NewClient error for parameter manager"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalNewPMClientFunc := newPMRegionalClientFunc
			defer func() { newPMRegionalClientFunc = originalNewPMClientFunc }()

			var capturedEndpoint string
			newPMRegionalClientFunc = func(ctx context.Context, opts ...option.ClientOption) (*parametermanager.Client, error) {
				if tt.newClientErr != nil {
					return nil, tt.newClientErr
				}
				for _, opt := range opts {
					if fmt.Sprintf("%T", opt) == endpointOptionTypeString {
						capturedEndpoint = fmt.Sprintf("%v", opt)
						break
					}
				}
				return parametermanager.NewClient(ctx, option.WithoutAuthentication(), option.WithEndpoint("localhost:1"))
			}

			client := GetRegionalParameterManagerClient(ctx, tt.region, tt.clientOptions)

			if tt.wantNil {
				if client != nil {
					t.Errorf("GetRegionalParameterManagerClient() with region '%s' = non-nil, want nil", tt.region)
					client.Close()
				}
				return
			}

			if client == nil {
				t.Fatalf("GetRegionalParameterManagerClient() with region '%s' = nil, want non-nil client. Mock NewClient error: %v", tt.region, tt.newClientErr)
			}

			// Client is not nil here, so deferring Close is safe.
			defer func() {
				if err := client.Close(); err != nil {
					t.Logf("Error closing client for region '%s': %v", tt.region, err)
				}
			}()

			if capturedEndpoint != tt.wantEndpoint {
				t.Errorf("GetRegionalParameterManagerClient() with region '%s' called NewClient with endpoint '%s', want '%s'", tt.region, capturedEndpoint, tt.wantEndpoint)
			}
		})
	}
}

func TestGetRegionalClientsDoNotMutateClientOptions(t *testing.T) {
	ctx := context.Background()
	sentinel1 := option.WithUserAgent("sentinel-1")
	sentinel2 := option.WithUserAgent("sentinel-2")

	backing := make([]option.ClientOption, 3)
	backing[0] = option.WithoutAuthentication()
	backing[1] = sentinel1
	backing[2] = sentinel2
	// Slice with spare capacity so an unguarded append would overwrite backing[1..2].
	opts := backing[:1]

	origSM := newSMRegionalClientFunc
	origSMREST := newSMRegionalRESTClientFunc
	origPM := newPMRegionalClientFunc
	t.Cleanup(func() {
		newSMRegionalClientFunc = origSM
		newSMRegionalRESTClientFunc = origSMREST
		newPMRegionalClientFunc = origPM
		vars.SetUniverseDomain(vars.DefaultUniverseDomain)
	})

	newSMRegionalClientFunc = func(ctx context.Context, _ ...option.ClientOption) (*secretmanager.Client, error) {
		return nil, fmt.Errorf("noop")
	}
	newSMRegionalRESTClientFunc = func(ctx context.Context, _ ...option.ClientOption) (*secretmanager.Client, error) {
		return nil, fmt.Errorf("noop")
	}
	newPMRegionalClientFunc = func(ctx context.Context, _ ...option.ClientOption) (*parametermanager.Client, error) {
		return nil, fmt.Errorf("noop")
	}

	_ = GetRegionalSecretManagerClient(ctx, "us-central1", opts)
	_ = GetRegionalParameterManagerClient(ctx, "us-central1", opts)

	vars.SetUniverseDomain("apis-tpczero.goog")
	_ = GetRegionalSecretManagerClient(ctx, "u-us-prp1", opts)

	if backing[1] != sentinel1 || backing[2] != sentinel2 {
		t.Errorf("caller clientOptions backing array was mutated: backing[1]=%v, backing[2]=%v", backing[1], backing[2])
	}
}

func TestGetRegionalClientsEnforceWithoutAuthentication(t *testing.T) {
	ctx := context.Background()
	noAuthType := fmt.Sprintf("%T", option.WithoutAuthentication())
	hasNoAuth := func(opts []option.ClientOption) bool {
		for _, opt := range opts {
			if fmt.Sprintf("%T", opt) == noAuthType {
				return true
			}
		}
		return false
	}

	origSM := newSMRegionalClientFunc
	origSMREST := newSMRegionalRESTClientFunc
	origPM := newPMRegionalClientFunc
	t.Cleanup(func() {
		newSMRegionalClientFunc = origSM
		newSMRegionalRESTClientFunc = origSMREST
		newPMRegionalClientFunc = origPM
		vars.SetUniverseDomain(vars.DefaultUniverseDomain)
	})

	var smNoAuth, smRESTNoAuth, pmNoAuth bool
	newSMRegionalClientFunc = func(_ context.Context, opts ...option.ClientOption) (*secretmanager.Client, error) {
		smNoAuth = hasNoAuth(opts)
		return nil, fmt.Errorf("noop")
	}
	newSMRegionalRESTClientFunc = func(_ context.Context, opts ...option.ClientOption) (*secretmanager.Client, error) {
		smRESTNoAuth = hasNoAuth(opts)
		return nil, fmt.Errorf("noop")
	}
	newPMRegionalClientFunc = func(_ context.Context, opts ...option.ClientOption) (*parametermanager.Client, error) {
		pmNoAuth = hasNoAuth(opts)
		return nil, fmt.Errorf("noop")
	}

	_ = GetRegionalSecretManagerClient(ctx, "us-central1", nil)
	_ = GetRegionalParameterManagerClient(ctx, "us-central1", nil)
	vars.SetUniverseDomain("apis-tpczero.goog")
	_ = GetRegionalSecretManagerClient(ctx, "u-us-prp1", nil)

	if !smNoAuth || !smRESTNoAuth || !pmNoAuth {
		t.Errorf("expected WithoutAuthentication option on all regional clients, got sm=%v smREST=%v pm=%v", smNoAuth, smRESTNoAuth, pmNoAuth)
	}
}

func TestGetRegionalClientsRejectInvalidRegion(t *testing.T) {
	ctx := context.Background()
	origSM := newSMRegionalClientFunc
	origSMREST := newSMRegionalRESTClientFunc
	origPM := newPMRegionalClientFunc
	t.Cleanup(func() {
		newSMRegionalClientFunc = origSM
		newSMRegionalRESTClientFunc = origSMREST
		newPMRegionalClientFunc = origPM
		vars.SetUniverseDomain(vars.DefaultUniverseDomain)
	})

	newSMRegionalClientFunc = func(context.Context, ...option.ClientOption) (*secretmanager.Client, error) {
		t.Fatal("newSMRegionalClientFunc should not be called for invalid region")
		return nil, nil
	}
	newSMRegionalRESTClientFunc = func(context.Context, ...option.ClientOption) (*secretmanager.Client, error) {
		t.Fatal("newSMRegionalRESTClientFunc should not be called for invalid region")
		return nil, nil
	}
	newPMRegionalClientFunc = func(context.Context, ...option.ClientOption) (*parametermanager.Client, error) {
		t.Fatal("newPMRegionalClientFunc should not be called for invalid region")
		return nil, nil
	}

	invalidRegions := []string{
		"",
		"us-central1#extra",
		"us-central1?foo",
		"user@us-central1",
		"us.central1",
		"us-central1:443",
		"us_central1",
		"US-CENTRAL1",
		"us-central1/extra",
		"averylonglocationnamethatexceedsthelimitallowed",
	}

	for _, region := range invalidRegions {
		vars.SetUniverseDomain(vars.DefaultUniverseDomain)
		if c := GetRegionalSecretManagerClient(ctx, region, nil); c != nil {
			t.Errorf("GetRegionalSecretManagerClient(%q) = non-nil, want nil", region)
		}
		if c := GetRegionalParameterManagerClient(ctx, region, nil); c != nil {
			t.Errorf("GetRegionalParameterManagerClient(%q) = non-nil, want nil", region)
		}
		vars.SetUniverseDomain("apis-tpczero.goog")
		if c := GetRegionalSecretManagerClient(ctx, region, nil); c != nil {
			t.Errorf("GetRegionalSecretManagerClient(%q) in TPC = non-nil, want nil", region)
		}
	}
}
