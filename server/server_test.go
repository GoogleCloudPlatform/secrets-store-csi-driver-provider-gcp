// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package server

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/config"
	"github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/vars"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gax-go/v2"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/credentials/oauth"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/testing/protocmp"
	"sigs.k8s.io/secrets-store-csi-driver/provider/v1alpha1"

	parametermanager "cloud.google.com/go/parametermanager/apiv1"
	"cloud.google.com/go/parametermanager/apiv1/parametermanagerpb"
	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
)

const regionalParameterVersion = "projects/project/locations/us-central1/parameters/parameterIdRegional/versions/versionId"
const globalParameterVersion = "projects/project/locations/global/parameters/parameterIdGlobal/versions/versionId"
const globalParameterVersion2 = "projects/project/locations/global/parameters/parameterIdGlobal/versions/versionId2"

func TestHandleMountEvent(t *testing.T) {
	parameterManagerFileMode := int32(0500) // decimal 320
	secretFileMode := int32(0600)           // decimal 384

	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/secrets/test/versions/latest",
				FileName:     "good1.txt",
			},
			{
				ResourceName: "projects/project/secrets/test/versions/latest",
				FileName:     "good2.txt",
				Mode:         &secretFileMode,
			},
			{
				ResourceName:   "projects/project/secrets/secretId/versions/latest",
				FileName:       "good3.txt",
				ExtractYAMLKey: "password",
			},
			{
				ResourceName:   globalParameterVersion,
				FileName:       "pm_good1.txt",
				ExtractJSONKey: "user",
			},
			{
				ResourceName: globalParameterVersion2,
				FileName:     "pm_good2.txt",
				Mode:         &parameterManagerFileMode,
			},
			{
				ResourceName:   regionalParameterVersion,
				FileName:       "pm_good3.txt",
				ExtractYAMLKey: "password",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	want := &v1alpha1.MountResponse{
		ObjectVersion: []*v1alpha1.ObjectVersion{
			{
				Id:      "projects/project/secrets/test/versions/latest",
				Version: "projects/project/secrets/test/versions/2",
			},
			{
				Id:      "projects/project/secrets/test/versions/latest",
				Version: "projects/project/secrets/test/versions/2",
			},
			{
				Id:      "projects/project/secrets/secretId/versions/latest",
				Version: "projects/project/secrets/secretId/versions/1",
			},
			{
				Id:      globalParameterVersion,
				Version: globalParameterVersion,
			},
			{
				Id:      globalParameterVersion2,
				Version: globalParameterVersion2,
			},
			{
				Id:      regionalParameterVersion,
				Version: regionalParameterVersion,
			},
		},
		Files: []*v1alpha1.File{
			{
				Path:     "good1.txt",
				Mode:     777,
				Contents: []byte("My Secret"),
			},
			{
				Path:     "good2.txt",
				Mode:     384, // octal 0600 as 6*64 = 384
				Contents: []byte("My Secret"),
			},
			{
				Path:     "good3.txt",
				Mode:     777,
				Contents: []byte("password@1234"),
			},
			{
				Path:     "pm_good1.txt",
				Mode:     777, // octal 0500 as 5*64 = 320
				Contents: []byte("admin"),
			},
			{
				Path:     "pm_good2.txt",
				Mode:     320, // octal 0500 as 5*64 = 320
				Contents: []byte("user: admin\npassword: password@1234"),
			},
			{
				Path:     "pm_good3.txt",
				Mode:     777,
				Contents: []byte("password@1234"),
			},
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			if req.Name == "projects/project/secrets/secretId/versions/latest" {
				return &secretmanagerpb.AccessSecretVersionResponse{
					Name: "projects/project/secrets/secretId/versions/1",
					Payload: &secretmanagerpb.SecretPayload{
						Data: []byte("password: password@1234"),
					},
				}, nil
			}
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: "projects/project/secrets/test/versions/2",
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte("My Secret"),
				},
			}, nil
		},
	})

	pmClient := mockParameterManagerClient(t, &mockParameterManagerServer{
		renderFn: func(ctx context.Context, req *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
			if req.Name == globalParameterVersion {
				data := []byte("{\"user\":\"admin\", \"password\":\"password@1234\"}")
				return &parametermanagerpb.RenderParameterVersionResponse{
					ParameterVersion: globalParameterVersion,
					RenderedPayload:  data,
				}, nil
			}
			data := []byte("user: admin\npassword: password@1234")
			return &parametermanagerpb.RenderParameterVersionResponse{
				ParameterVersion: globalParameterVersion2,
				RenderedPayload:  data,
			}, nil
		},
	})

	regionalPmClient := mockParameterManagerClient(t, &mockParameterManagerServer{
		renderFn: func(ctx context.Context, _ *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
			data := []byte("user: admin\npassword: password@1234")
			return &parametermanagerpb.RenderParameterVersionResponse{
				ParameterVersion: regionalParameterVersion,
				RenderedPayload:  data,
			}, nil
		},
	})

	regionalSmClients := make(map[string]*secretmanager.Client)
	regionalPmClients := make(map[string]*parametermanager.Client)
	regionalPmClients["us-central1"] = regionalPmClient

	server := &Server{
		SecretClient:                    client,
		ParameterManagerClient:          pmClient,
		RegionalSecretClients:           regionalSmClients,
		ServerClientOptions:             []option.ClientOption{},
		RegionalParameterManagerClients: regionalPmClients,
	}
	got, err := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if err != nil {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", err)
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("handleMountEvent() returned unexpected response (-want +got):\n%s", diff)
	}
}

func TestHandleMountBothSMKeyJSONYAMLKeyProvided(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName:   "projects/project/secrets/test/versions/latest",
				FileName:       "good1.txt",
				ExtractJSONKey: "user",
				ExtractYAMLKey: "password",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, _ *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: "projects/project/secrets/test/versions/2",
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte("user: admin\npassword: password@1234"),
				},
			}, nil
		},
	})
	regionalSmClients := make(map[string]*secretmanager.Client)

	server := &Server{
		SecretClient:          client,
		RegionalSecretClients: regionalSmClients,
		ServerClientOptions:   []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)

	if !strings.Contains(got.Error(), "Internal") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "both ExtractJSONKey and ExtractYAMLKey can't be simultaneously non empty strings") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
}

// The resource name must not be used as a format string: a name containing
// "%" would otherwise mangle the error message.
func TestHandleMountBothSMKeyJSONYAMLKeyProvidedPercentInName(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName:   "projects/project/secrets/100%25/versions/latest",
				FileName:       "good1.txt",
				ExtractJSONKey: "user",
				ExtractYAMLKey: "password",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, _ *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: "projects/project/secrets/100%25/versions/2",
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte("user: admin\npassword: password@1234"),
				},
			}, nil
		},
	})

	server := &Server{
		SecretClient:          client,
		RegionalSecretClients: make(map[string]*secretmanager.Client),
		ServerClientOptions:   []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if got == nil {
		t.Fatal("handleMountEvent() got err = nil, want an error")
	}
	if !strings.Contains(got.Error(), "projects/project/secrets/100%25/versions/latest") {
		t.Errorf("handleMountEvent() got err = %v, want the resource name", got)
	}
	if !strings.Contains(got.Error(), "both ExtractJSONKey and ExtractYAMLKey can't be simultaneously non empty strings") {
		t.Errorf("handleMountEvent() got err = %v, want the message", got)
	}
	if strings.Contains(got.Error(), "%!") {
		t.Errorf("handleMountEvent() got err = %v, want no formatting artifacts", got)
	}
}

func TestHandleMountBothPMKeyJSONYAMLKeyProvided(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName:   globalParameterVersion,
				FileName:       "pm_good1.txt",
				ExtractJSONKey: "user",
				ExtractYAMLKey: "password",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	pmClient := mockParameterManagerClient(t, &mockParameterManagerServer{
		renderFn: func(ctx context.Context, _ *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
			data := []byte("user: admin\npassword: password@1234")
			return &parametermanagerpb.RenderParameterVersionResponse{
				ParameterVersion: globalParameterVersion2,
				RenderedPayload:  data,
			}, nil
		},
	})
	regionalPmClients := make(map[string]*parametermanager.Client)

	server := &Server{
		ParameterManagerClient:          pmClient,
		RegionalParameterManagerClients: regionalPmClients,
		ServerClientOptions:             []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)

	if !strings.Contains(got.Error(), "Internal") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "both ExtractJSONKey and ExtractYAMLKey can't be simultaneously non empty strings") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
}

// Even 1 error results in error in mounting
func TestHandleMountEventSMErrorPMVersionOK(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/secrets/test/versions/latest",
				FileName:     "good1.txt",
			},
			{
				ResourceName: globalParameterVersion,
				FileName:     "pm_good1.txt",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, _ *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return nil, status.Error(codes.FailedPrecondition, "Secret is Disabled")
		},
	})

	pmClient := mockParameterManagerClient(t, &mockParameterManagerServer{
		renderFn: func(ctx context.Context, _ *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
			data := []byte(`user: admin
password: password@1234`)
			return &parametermanagerpb.RenderParameterVersionResponse{
				ParameterVersion: globalParameterVersion2,
				RenderedPayload:  data,
			}, nil
		},
	})

	regionalSmClients := make(map[string]*secretmanager.Client)
	regionalPmClients := make(map[string]*parametermanager.Client)

	server := &Server{
		SecretClient:                    client,
		ParameterManagerClient:          pmClient,
		RegionalSecretClients:           regionalSmClients,
		RegionalParameterManagerClients: regionalPmClients,
		ServerClientOptions:             []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if !strings.Contains(got.Error(), "Internal") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
}

func TestHandleMountEventPMErrorSMVersionOK(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/secrets/test/versions/latest",
				FileName:     "good1.txt",
			},
			{
				ResourceName: globalParameterVersion,
				FileName:     "pm_good1.txt",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, _ *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: "projects/project/secrets/test/versions/2",
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte("My Secret"),
				},
			}, nil
		},
	})

	pmClient := mockParameterManagerClient(t, &mockParameterManagerServer{
		renderFn: func(ctx context.Context, _ *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
			return nil, status.Error(codes.FailedPrecondition, "Parameter version is disabled")
		},
	})

	regionalSmClients := make(map[string]*secretmanager.Client)
	regionalPmClients := make(map[string]*parametermanager.Client)

	server := &Server{
		SecretClient:                    client,
		ParameterManagerClient:          pmClient,
		RegionalSecretClients:           regionalSmClients,
		RegionalParameterManagerClients: regionalPmClients,
		ServerClientOptions:             []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if !strings.Contains(got.Error(), "Internal") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
}

func TestHandleMountEventsSMInvalidLocations(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/locations/very-very-very-very-very-very-very-very-long-location/secrets/test/versions/latest",
				FileName:     "good1.txt",
			},
			{
				ResourceName: "projects/project/locations/us-central1#extra/secrets/test/versions/latest",
				FileName:     "good2.txt",
			},
			{
				ResourceName: "projects/project/locations/split/location/secrets/test/versions/latest",
				FileName:     "good1.txt",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	client := mock(t, &mockSecretServer{})
	regionalClients := make(map[string]*secretmanager.Client)
	server := &Server{
		SecretClient:          client,
		RegionalSecretClients: regionalClients,
		ServerClientOptions:   []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if !strings.Contains(got.Error(), "Invalid location") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "unknown resource type") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
}

func TestHandleMountEventsPMInvalidLocations(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/locations/very-very-very-very-very-very-very-very-long-location/parameters/test/versions/parameterVersionId",
				FileName:     "pm_good1.txt",
			},
			{
				ResourceName: "projects/project/locations/us-central1#extra/parameters/test/versions/parameterVersionId",
				FileName:     "pm_good2.txt",
			},
			{
				ResourceName: "projects/project/locations/split/location/parameters/test/versions/latest",
				FileName:     "good1.txt",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	client := mockParameterManagerClient(t, &mockParameterManagerServer{})
	regionalClients := make(map[string]*parametermanager.Client)
	server := &Server{
		ParameterManagerClient:          client,
		RegionalParameterManagerClients: regionalClients,
		ServerClientOptions:             []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if !strings.Contains(got.Error(), "Invalid location") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "unknown resource type") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
}

func TestHandleMountEventSMMultipleErrors(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/secrets/test-a/versions/1",
				FileName:     "good1.txt",
			},
			{
				ResourceName: "projects/project/secrets/test-a/versions/2",
				FileName:     "bad1.txt",
			},
			{
				ResourceName: "projects/project/secrets/test-b/versions/latest",
				FileName:     "bad2.txt",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			switch req.Name {
			case "projects/project/secrets/test-a/versions/1":
				return &secretmanagerpb.AccessSecretVersionResponse{
					Name: "projects/project/secrets/test-a/versions/1",
					Payload: &secretmanagerpb.SecretPayload{
						Data: []byte("good data"),
					},
				}, nil
			case "projects/project/secrets/test-a/versions/2":
				return nil, status.Error(codes.FailedPrecondition, "Secret is Disabled")
			case "projects/project/secrets/test-b/versions/latest":
				return nil, status.Error(codes.PermissionDenied, "User does not have permission on secret")
			default:
				return nil, status.Error(codes.NotFound, "Secret not found")
			}
		},
	})

	regionalClients := make(map[string]*secretmanager.Client)

	server := &Server{
		SecretClient:          client,
		RegionalSecretClients: regionalClients,
		ServerClientOptions:   []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if !strings.Contains(got.Error(), "Internal") { // outermost level error
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "FailedPrecondition") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "PermissionDenied") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
}

func TestHandleMountEventPMMultipleErrors(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: globalParameterVersion,
				FileName:     "pm_good1.txt",
			},
			{
				ResourceName: globalParameterVersion2,
				FileName:     "pm_bad1.txt",
			},
			{
				ResourceName: regionalParameterVersion,
				FileName:     "pm_bad2.txt",
			},
			{
				ResourceName: fmt.Sprintf("%s3", globalParameterVersion),
				FileName:     "pm_bad3.txt",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	client := mockParameterManagerClient(t, &mockParameterManagerServer{
		renderFn: func(ctx context.Context, req *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
			switch req.Name {
			case globalParameterVersion:
				data := []byte("user: admin\npassword: password@1234")
				return &parametermanagerpb.RenderParameterVersionResponse{
					ParameterVersion: globalParameterVersion,
					RenderedPayload:  data,
				}, nil
			case globalParameterVersion2:
				return nil, status.Error(codes.FailedPrecondition, "ParameterVersion is Disabled")
			case regionalParameterVersion:
				return nil, status.Error(codes.PermissionDenied, "User does not have permission on secret")
			default:
				return nil, status.Error(codes.NotFound, "ParameterVersion not found")
			}
		},
	})

	regionalClients := make(map[string]*parametermanager.Client)
	regionalClients["us-central1"] = client

	server := &Server{
		ParameterManagerClient:          client,
		RegionalParameterManagerClients: regionalClients,
		ServerClientOptions:             []option.ClientOption{},
	}
	_, got := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if !strings.Contains(got.Error(), "Internal") { // Outermost level error
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "FailedPrecondition") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "PermissionDenied") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
	if !strings.Contains(got.Error(), "NotFound") {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", got)
	}
}

func TestHandleMountEventForRegionalSecret(t *testing.T) {
	secretFileMode := int32(0600) // decimal 384
	const secretVersionByAlias = "projects/project/locations/us-central1/secrets/test/versions/latest"
	const secretVersionByID = "projects/project/locations/us-central1/secrets/test/versions/2"

	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: secretVersionByAlias,
				FileName:     "good1.txt",
			},
			{
				ResourceName: secretVersionByAlias,
				FileName:     "good2.txt",
				Mode:         &secretFileMode,
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	want := &v1alpha1.MountResponse{
		ObjectVersion: []*v1alpha1.ObjectVersion{
			{
				Id:      secretVersionByAlias,
				Version: secretVersionByID,
			},
			{
				Id:      secretVersionByAlias,
				Version: secretVersionByID,
			},
		},
		Files: []*v1alpha1.File{
			{
				Path:     "good1.txt",
				Mode:     777,
				Contents: []byte("My Secret"),
			},
			{
				Path:     "good2.txt",
				Mode:     384, // octal 0600
				Contents: []byte("My Secret"),
			},
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, _ *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: secretVersionByID,
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte("Global Secret"),
				},
			}, nil
		},
	})

	regionalClient := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, _ *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: secretVersionByID,
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte("My Secret"),
				},
			}, nil
		},
	})

	regionalClients := make(map[string]*secretmanager.Client)

	regionalClients["us-central1"] = regionalClient

	server := &Server{
		SecretClient:          client,
		RegionalSecretClients: regionalClients,
		ServerClientOptions:   []option.ClientOption{},
	}
	got, err := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if err != nil {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", err)
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("handleMountEvent() returned unexpected response (-want +got):\n%s", diff)
	}
}

func TestHandleMountEventForExtractJSONKey(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/secrets/test/versions/latest",
				FileName:     "good1.txt",
			},
			{
				ResourceName:   "projects/project/secrets/test/versions/latest",
				FileName:       "good2.txt",
				ExtractJSONKey: "user",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	want := &v1alpha1.MountResponse{
		ObjectVersion: []*v1alpha1.ObjectVersion{
			{
				Id:      "projects/project/secrets/test/versions/latest",
				Version: "projects/project/secrets/test/versions/2",
			},
			{
				Id:      "projects/project/secrets/test/versions/latest",
				Version: "projects/project/secrets/test/versions/2",
			},
		},
		Files: []*v1alpha1.File{
			{
				Path:     "good1.txt",
				Mode:     777,
				Contents: []byte(`{"user": "admin", "password": "password@1234"}`),
			},
			{
				Path:     "good2.txt",
				Mode:     777,
				Contents: []byte("admin"),
			},
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, _ *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: "projects/project/secrets/test/versions/2",
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte(`{"user": "admin", "password": "password@1234"}`),
				},
			}, nil
		},
	})

	regionalClients := make(map[string]*secretmanager.Client)
	server := &Server{
		SecretClient:          client,
		RegionalSecretClients: regionalClients,
		ServerClientOptions:   []option.ClientOption{},
	}
	got, err := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if err != nil {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", err)
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("handleMountEvent() returned unexpected response (-want +got):\n%s", diff)
	}
}

func TestHandleMountEventForRegionalSecretExtractJSONKey(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/locations/us-central1/secrets/test/versions/latest",
				FileName:     "good1.txt",
			},
			{
				ResourceName:   "projects/project/locations/us-central1/secrets/test/versions/latest",
				FileName:       "good2.txt",
				ExtractJSONKey: "user",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	want := &v1alpha1.MountResponse{
		ObjectVersion: []*v1alpha1.ObjectVersion{
			{
				Id:      "projects/project/locations/us-central1/secrets/test/versions/latest",
				Version: "projects/project/locations/us-central1/secrets/test/versions/2",
			},
			{
				Id:      "projects/project/locations/us-central1/secrets/test/versions/latest",
				Version: "projects/project/locations/us-central1/secrets/test/versions/2",
			},
		},
		Files: []*v1alpha1.File{
			{
				Path:     "good1.txt",
				Mode:     777,
				Contents: []byte(`{"user":"admin", "password":"password@1234"}`),
			},
			{
				Path:     "good2.txt",
				Mode:     777,
				Contents: []byte("admin"),
			},
		},
	}

	regionalClient := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, _ *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: "projects/project/locations/us-central1/secrets/test/versions/2",
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte(`{"user":"admin", "password":"password@1234"}`),
				},
			}, nil
		},
	})

	regionalClients := make(map[string]*secretmanager.Client)
	regionalClients["us-central1"] = regionalClient

	server := &Server{
		SecretClient:          regionalClient,
		RegionalSecretClients: regionalClients,
		ServerClientOptions:   []option.ClientOption{},
	}

	got, err := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if err != nil {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", err)
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("handleMountEvent() returned unexpected response (-want +got):\n%s", diff)
	}
}
func TestHandleMountEventForMultipleSecretsExtractJSONKey(t *testing.T) {
	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName:   "projects/project/secrets/test1/versions/latest",
				FileName:       "good1.txt",
				ExtractJSONKey: "user",
			},
			{
				ResourceName:   "projects/project/locations/us-central1/secrets/test2/versions/latest",
				FileName:       "good2.txt",
				ExtractJSONKey: "user",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	want := &v1alpha1.MountResponse{
		ObjectVersion: []*v1alpha1.ObjectVersion{
			{
				Id:      "projects/project/secrets/test1/versions/latest",
				Version: "projects/project/secrets/test1/versions/2",
			},
			{
				Id:      "projects/project/locations/us-central1/secrets/test2/versions/latest",
				Version: "projects/project/locations/us-central1/secrets/test2/versions/2",
			},
		},
		Files: []*v1alpha1.File{
			{
				Path:     "good1.txt",
				Mode:     777,
				Contents: []byte("admin"),
			},
			{
				Path:     "good2.txt",
				Mode:     777,
				Contents: []byte("admin2"),
			},
		},
	}

	client := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			switch req.Name {
			case "projects/project/secrets/test1/versions/latest":
				return &secretmanagerpb.AccessSecretVersionResponse{
					Name: "projects/project/secrets/test1/versions/2",
					Payload: &secretmanagerpb.SecretPayload{
						Data: []byte(`{"user":"admin", "password":"password@1234"}`),
					},
				}, nil
			case "projects/project/locations/us-central1/secrets/test2/versions/latest":
				return &secretmanagerpb.AccessSecretVersionResponse{
					Name: "projects/project/locations/us-central1/secrets/test2/versions/2",
					Payload: &secretmanagerpb.SecretPayload{
						Data: []byte(`{"user":"admin2", "password":"password@12345"}`),
					},
				}, nil
			default:
				return nil, nil
			}
		},
	})

	regionalClients := make(map[string]*secretmanager.Client)
	regionalClients["us-central1"] = client

	server := &Server{
		SecretClient:          client,
		RegionalSecretClients: regionalClients,
		ServerClientOptions:   []option.ClientOption{},
	}

	got, err := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if err != nil {
		t.Errorf("handleMountEvent() got err = %v, want err = nil", err)
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("handleMountEvent() returned unexpected response (-want +got):\n%s", diff)
	}
}

func TestHandleMountEventParameterManagerRejectedInTPCUniverse(t *testing.T) {
	t.Cleanup(func() {
		vars.SetUniverseDomain(vars.DefaultUniverseDomain)
	})
	vars.SetUniverseDomain("apis-tpczero.goog")

	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: globalParameterVersion,
				FileName:     "pm_tpc.txt",
			},
		},
		Permissions: 777,
		PodInfo: &config.PodInfo{
			Namespace: "default",
			Name:      "test-pod",
		},
	}

	server := &Server{
		RegionalSecretClients:           make(map[string]*secretmanager.Client),
		RegionalParameterManagerClients: make(map[string]*parametermanager.Client),
		ServerClientOptions:             []option.ClientOption{},
	}

	_, err := handleMountEvent(context.Background(), oauth.TokenSource{TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"})}, cfg, server)
	if err == nil {
		t.Fatalf("handleMountEvent() in TPC with Parameter Manager resource got nil error, want error")
	}
	if !strings.Contains(err.Error(), `parameter manager is not supported in universe "apis-tpczero.goog"`) {
		t.Errorf("handleMountEvent() error = %v, want message containing parameter manager is not supported in universe", err)
	}
}

func TestHandleMountEventConcurrentRegionalClients(t *testing.T) {
	conn := mockCombinedConn(
		t,
		&mockSecretServer{
			accessFn: func(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
				return &secretmanagerpb.AccessSecretVersionResponse{
					Name: req.Name,
					Payload: &secretmanagerpb.SecretPayload{
						Data: []byte("secret:" + req.Name),
					},
				}, nil
			},
		},
		&mockParameterManagerServer{
			renderFn: func(ctx context.Context, req *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
				return &parametermanagerpb.RenderParameterVersionResponse{
					ParameterVersion: req.Name,
					RenderedPayload:  []byte("param:" + req.Name),
				}, nil
			},
		},
	)

	preCachedSM := mock(t, &mockSecretServer{
		accessFn: func(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
			return &secretmanagerpb.AccessSecretVersionResponse{
				Name: req.Name,
				Payload: &secretmanagerpb.SecretPayload{
					Data: []byte("secret:" + req.Name),
				},
			}, nil
		},
	})
	preCachedPM := mockParameterManagerClient(t, &mockParameterManagerServer{
		renderFn: func(ctx context.Context, req *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
			return &parametermanagerpb.RenderParameterVersionResponse{
				ParameterVersion: req.Name,
				RenderedPayload:  []byte("param:" + req.Name),
			}, nil
		},
	})

	server := &Server{
		RegionalSecretClients: map[string]*secretmanager.Client{
			"us-central1": preCachedSM,
		},
		RegionalParameterManagerClients: map[string]*parametermanager.Client{
			"us-central1": preCachedPM,
		},
		ServerClientOptions: []option.ClientOption{
			option.WithoutAuthentication(),
			option.WithGRPCConn(conn),
		},
	}

	const numGoroutines = 32
	const numRegions = 12

	start := make(chan struct{})
	errCh := make(chan error, numGoroutines)
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			region := "us-central1"
			if id%4 != 0 {
				region = fmt.Sprintf("region-%d", id%numRegions)
			}
			secretURI := fmt.Sprintf("projects/project/locations/%s/secrets/s-%d/versions/latest", region, id)
			paramURI := fmt.Sprintf("projects/project/locations/%s/parameters/p-%d/versions/v1", region, id)

			cfg := &config.MountConfig{
				Secrets: []*config.Secret{
					{
						ResourceName: secretURI,
						FileName:     "secret.txt",
					},
					{
						ResourceName: paramURI,
						FileName:     "param.txt",
					},
				},
				Permissions: 0644,
				PodInfo: &config.PodInfo{
					Namespace: "default",
					Name:      fmt.Sprintf("pod-%d", id),
				},
			}

			<-start
			resp, err := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
			if err != nil {
				errCh <- fmt.Errorf("goroutine %d (region %s): handleMountEvent() err = %v", id, region, err)
				return
			}
			if len(resp.Files) != 2 {
				errCh <- fmt.Errorf("goroutine %d: got %d files, want 2", id, len(resp.Files))
				return
			}
			if got, want := string(resp.Files[0].Contents), "secret:"+secretURI; got != want {
				errCh <- fmt.Errorf("goroutine %d: secret content = %q, want %q", id, got, want)
				return
			}
			if got, want := string(resp.Files[1].Contents), "param:"+paramURI; got != want {
				errCh <- fmt.Errorf("goroutine %d: param content = %q, want %q", id, got, want)
				return
			}
		}(i)
	}

	close(start)
	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}

	// us-central1 (pre-cached) plus region-{1,2,3,5,6,7,9,10,11} (9 uncached regions)
	const wantCachedRegions = 10
	if got := len(server.RegionalSecretClients); got != wantCachedRegions {
		t.Errorf("len(RegionalSecretClients) = %d, want %d", got, wantCachedRegions)
	}
	for region, c := range server.RegionalSecretClients {
		if c == nil {
			t.Errorf("RegionalSecretClients[%q] is nil", region)
		}
	}
	if got := len(server.RegionalParameterManagerClients); got != wantCachedRegions {
		t.Errorf("len(RegionalParameterManagerClients) = %d, want %d", got, wantCachedRegions)
	}
	for region, c := range server.RegionalParameterManagerClients {
		if c == nil {
			t.Errorf("RegionalParameterManagerClients[%q] is nil", region)
		}
	}
}

func TestHandleMountEventNilRegionalMaps(t *testing.T) {
	conn := mockCombinedConn(
		t,
		&mockSecretServer{
			accessFn: func(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
				return &secretmanagerpb.AccessSecretVersionResponse{
					Name:    req.Name,
					Payload: &secretmanagerpb.SecretPayload{Data: []byte("regional-secret")},
				}, nil
			},
		},
		&mockParameterManagerServer{
			renderFn: func(ctx context.Context, req *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
				return &parametermanagerpb.RenderParameterVersionResponse{
					ParameterVersion: req.Name,
					RenderedPayload:  []byte("regional-param"),
				}, nil
			},
		},
	)

	// Intentionally leave RegionalSecretClients and RegionalParameterManagerClients nil.
	server := &Server{
		ServerClientOptions: []option.ClientOption{
			option.WithoutAuthentication(),
			option.WithGRPCConn(conn),
		},
	}

	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/locations/europe-west1/secrets/test/versions/latest",
				FileName:     "secret.txt",
			},
			{
				ResourceName: "projects/project/locations/europe-west1/parameters/test/versions/v1",
				FileName:     "param.txt",
			},
		},
		Permissions: 0644,
		PodInfo:     &config.PodInfo{Namespace: "default", Name: "test-pod"},
	}

	resp, err := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if err != nil {
		t.Fatalf("handleMountEvent() with nil regional maps got err = %v, want nil", err)
	}
	if len(resp.Files) != 2 {
		t.Fatalf("got %d files, want 2", len(resp.Files))
	}
	if got := string(resp.Files[0].Contents); got != "regional-secret" {
		t.Errorf("secret content = %q, want %q", got, "regional-secret")
	}
	if got := string(resp.Files[1].Contents); got != "regional-param" {
		t.Errorf("param content = %q, want %q", got, "regional-param")
	}
}

func TestHandleMountEventRegionalClientCreationFailure(t *testing.T) {
	// Invalid credentials file causes NewClient to fail immediately without network I/O.
	badOpts := []option.ClientOption{
		option.WithAuthCredentialsFile(option.ServiceAccount, "/nonexistent/path/to/credentials.json"),
	}

	server := &Server{
		RegionalSecretClients:           make(map[string]*secretmanager.Client),
		RegionalParameterManagerClients: make(map[string]*parametermanager.Client),
		ServerClientOptions:             badOpts,
	}

	cfg := &config.MountConfig{
		Secrets: []*config.Secret{
			{
				ResourceName: "projects/project/locations/us-east1/secrets/test/versions/latest",
				FileName:     "secret.txt",
			},
			{
				ResourceName: "projects/project/locations/us-east1/parameters/test/versions/v1",
				FileName:     "param.txt",
			},
		},
		Permissions: 0644,
		PodInfo:     &config.PodInfo{Namespace: "default", Name: "test-pod"},
	}

	_, err := handleMountEvent(context.Background(), NewFakeCreds(), cfg, server)
	if err == nil {
		t.Fatalf("handleMountEvent() got nil error, want error when regional client creation fails")
	}
	if !strings.Contains(err.Error(), `failed to create regional secret manager client for location "us-east1"`) {
		t.Errorf("handleMountEvent() err = %v, want secret manager client creation failure", err)
	}
	if !strings.Contains(err.Error(), `failed to create regional parameter manager client for location "us-east1"`) {
		t.Errorf("handleMountEvent() err = %v, want parameter manager client creation failure", err)
	}
	if _, ok := server.RegionalSecretClients["us-east1"]; ok {
		t.Errorf("RegionalSecretClients cached failed nil entry for us-east1")
	}
	if _, ok := server.RegionalParameterManagerClients["us-east1"]; ok {
		t.Errorf("RegionalParameterManagerClients cached failed nil entry for us-east1")
	}
}

func TestOrchestratorNilClientReturnsError(t *testing.T) {
	server := &Server{}
	callAuth := gax.WithGRPCOptions(grpc.PerRPCCredentials(NewFakeCreds()))

	tests := []struct {
		name        string
		resourceURI string
		wantErrPart string
	}{
		{
			name:        "nil global secret client",
			resourceURI: "projects/project/secrets/test/versions/latest",
			wantErrPart: "secret manager client not initialized",
		},
		{
			name:        "nil regional secret client",
			resourceURI: "projects/project/locations/us-central1/secrets/test/versions/latest",
			wantErrPart: `secret manager client not initialized for location "us-central1"`,
		},
		{
			name:        "nil global parameter manager client",
			resourceURI: globalParameterVersion,
			wantErrPart: "parameter manager client not initialized",
		},
		{
			name:        "nil regional parameter manager client",
			resourceURI: regionalParameterVersion,
			wantErrPart: `parameter manager client not initialized for location "us-central1"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := make(chan *Resource, 1)
			var wg sync.WaitGroup
			wg.Add(1)
			rf := &resourceFetcher{
				ResourceURI: tt.resourceURI,
				FileName:    "out.txt",
			}
			rf.Orchestrator(context.Background(), server, &callAuth, ch, &wg)
			wg.Wait()
			res := <-ch
			if res == nil || res.Err == nil {
				t.Fatalf("Orchestrator() got res = %+v, want non-nil error", res)
			}
			if !strings.Contains(res.Err.Error(), tt.wantErrPart) {
				t.Errorf("Orchestrator() err = %v, want substring %q", res.Err, tt.wantErrPart)
			}
		})
	}
}

// mockCombinedConn builds a gRPC ClientConn talking to an in-memory server that
// serves both SecretManagerService and ParameterManager.
func mockCombinedConn(t testing.TB, sm *mockSecretServer, pm *mockParameterManagerServer) *grpc.ClientConn {
	t.Helper()
	l := bufconn.Listen(1024 * 1024)
	s := grpc.NewServer()
	secretmanagerpb.RegisterSecretManagerServiceServer(s, sm)
	parametermanagerpb.RegisterParameterManagerServer(s, pm)

	go func() {
		if err := s.Serve(l); err != nil {
			t.Errorf("server error: %v", err)
		}
	}()

	conn, err := grpc.NewClient("passthrough:whatever", grpc.WithContextDialer(
		func(context.Context, string) (net.Conn, error) {
			return l.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		s.GracefulStop()
		l.Close()
		t.Fatalf("failed to dial: %v", err)
	}

	t.Cleanup(func() {
		conn.Close()
		s.GracefulStop()
		l.Close()
	})
	return conn
}

// mock builds a secretmanager.Client talking to a real in-memory secretmanager
// GRPC server of the *mockSecretServer.
func mock(t testing.TB, m *mockSecretServer) *secretmanager.Client {
	t.Helper()
	l := bufconn.Listen(1024 * 1024)
	s := grpc.NewServer()
	secretmanagerpb.RegisterSecretManagerServiceServer(s, m)

	go func() {
		if err := s.Serve(l); err != nil {
			t.Errorf("server error: %v", err)
		}
	}()

	conn, err := grpc.NewClient("passthrough:whatever", grpc.WithContextDialer(
		func(context.Context, string) (net.Conn, error) {
			return l.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("failed to dial: %v", err)
	}

	client, err := secretmanager.NewClient(context.Background(), option.WithoutAuthentication(), option.WithGRPCConn(conn))
	shutdown := func() {
		t.Log("shutdown called")
		conn.Close()
		s.GracefulStop()
		l.Close()
	}
	if err != nil {
		shutdown()
		t.Fatal(err)
	}

	t.Cleanup(shutdown)
	return client
}

// mockParameterManagerClient builds a parametermanager.Client talking to a real in-memory parametermanager
// GRPC server of the *mockParameterManagerServer.
func mockParameterManagerClient(t testing.TB, m *mockParameterManagerServer) *parametermanager.Client {
	t.Helper()
	l := bufconn.Listen(1024 * 1024)
	s := grpc.NewServer()
	parametermanagerpb.RegisterParameterManagerServer(s, m)

	go func() {
		if err := s.Serve(l); err != nil {
			t.Errorf("server error: %v", err)
		}
	}()

	conn, err := grpc.NewClient("passthrough:whatever", grpc.WithContextDialer(
		func(context.Context, string) (net.Conn, error) {
			return l.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("failed to dial: %v", err)
	}

	client, err := parametermanager.NewClient(context.Background(), option.WithoutAuthentication(), option.WithGRPCConn(conn))
	shutdown := func() {
		t.Log("shutdown called")
		conn.Close()
		s.GracefulStop()
		l.Close()
	}
	if err != nil {
		shutdown()
		t.Fatal(err)
	}

	t.Cleanup(shutdown)
	return client
}

// mockSecretServer matches the secremanagerpb.SecretManagerServiceServer
// interface and allows the AccessSecretVersion implementation to be stubbed
// with the accessFn function.
type mockSecretServer struct {
	secretmanagerpb.UnimplementedSecretManagerServiceServer
	accessFn func(context.Context, *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error)
}

func (s *mockSecretServer) AccessSecretVersion(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest) (*secretmanagerpb.AccessSecretVersionResponse, error) {
	if s.accessFn == nil {
		return nil, status.Error(codes.Unimplemented, "mock does not implement accessFn")
	}
	return s.accessFn(ctx, req)
}

// mockParameterManagerServer matches the parametermanagerpb.ParameterManagerServiceServer
// interface and allows the RenderParameterVersion implementation to be stubbed
// with the renderFn function.
type mockParameterManagerServer struct {
	parametermanagerpb.UnimplementedParameterManagerServer
	renderFn func(context.Context, *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error)
}

func (pm *mockParameterManagerServer) RenderParameterVersion(ctx context.Context, req *parametermanagerpb.RenderParameterVersionRequest) (*parametermanagerpb.RenderParameterVersionResponse, error) {
	if pm.renderFn == nil {
		return nil, status.Error(codes.Unimplemented, "mock does not implement renderFn")
	}
	return pm.renderFn(ctx, req)
}

// fakeCreds will adhere to the credentials.PerRPCCredentials interface to add
// empty credentials on a per-rpc basis.
type fakeCreds struct{}

func NewFakeCreds() fakeCreds {
	return fakeCreds{}
}

// GetRequestMetadata gets the request metadata as a map from a TokenSource.
func (f fakeCreds) GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error) {
	return map[string]string{
		"authorization": "fake",
	}, nil
}

// RequireTransportSecurity indicates whether the credentials requires transport security.
// Since these are fake credentials for use with mock local server this is set to false.
func (f fakeCreds) RequireTransportSecurity() bool {
	return false
}
