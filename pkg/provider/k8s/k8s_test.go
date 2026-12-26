// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package k8s

import (
	"context"
	"errors"
	"testing"

	admissionregistration "k8s.io/api/admissionregistration/v1"
	appsV1 "k8s.io/api/apps/v1"
	batchV1 "k8s.io/api/batch/v1"
	apiCoreV1 "k8s.io/api/core/v1"
	apiNetworkingV1 "k8s.io/api/networking/v1"
	rbac "k8s.io/api/rbac/v1"
	apiErrors "k8s.io/apimachinery/pkg/api/errors"
	apiMetaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func TestExtractWave(t *testing.T) {
	tests := []struct {
		fileName string
		want     int
	}{
		{"4_fake-webserver.yaml", 4},
		{"path/to/5_prometheus-test-pr_deployment.yaml", 5},
		{"10_loadgen.yaml", 10},
		{"1_namespace.yaml", 1},
		{"no_number.yaml", 0},
		{"", 0},
		{"nodash", 0},
		{"/etc/scaler/webserver.yaml", 0},
	}
	for _, tt := range tests {
		t.Run(tt.fileName, func(t *testing.T) {
			got := extractWave(tt.fileName)
			if got != tt.want {
				t.Errorf("extractWave(%q) = %d, want %d", tt.fileName, got, tt.want)
			}
		})
	}
}

// deleteCase describes one kind handled by ResourceDelete.
type deleteCase struct {
	kind     string
	resource string // Resource name used by the fake clientset reactors.
	group    string
	version  string
	// build returns the typed object, with TypeMeta set the way the manifest decoder does.
	build func(gvk schema.GroupVersionKind) runtime.Object
}

func deleteCases() []deleteCase {
	meta := func(name string) apiMetaV1.ObjectMeta {
		return apiMetaV1.ObjectMeta{Name: name, Namespace: "ns"}
	}
	clusterMeta := func(name string) apiMetaV1.ObjectMeta {
		return apiMetaV1.ObjectMeta{Name: name}
	}
	tm := func(gvk schema.GroupVersionKind) apiMetaV1.TypeMeta {
		return apiMetaV1.TypeMeta{APIVersion: gvk.GroupVersion().String(), Kind: gvk.Kind}
	}
	return []deleteCase{
		{"ClusterRole", "clusterroles", "rbac.authorization.k8s.io", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &rbac.ClusterRole{TypeMeta: tm(g), ObjectMeta: clusterMeta("obj")}
		}},
		{"ClusterRoleBinding", "clusterrolebindings", "rbac.authorization.k8s.io", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &rbac.ClusterRoleBinding{TypeMeta: tm(g), ObjectMeta: clusterMeta("obj")}
		}},
		{"ConfigMap", "configmaps", "", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &apiCoreV1.ConfigMap{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"DaemonSet", "daemonsets", "apps", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &appsV1.DaemonSet{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"Deployment", "deployments", "apps", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &appsV1.Deployment{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"StatefulSet", "statefulsets", "apps", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &appsV1.StatefulSet{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"Job", "jobs", "batch", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &batchV1.Job{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"Ingress", "ingresses", "networking.k8s.io", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &apiNetworkingV1.Ingress{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"IngressClass", "ingressclasses", "networking.k8s.io", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &apiNetworkingV1.IngressClass{TypeMeta: tm(g), ObjectMeta: clusterMeta("obj")}
		}},
		{"Namespace", "namespaces", "", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &apiCoreV1.Namespace{TypeMeta: tm(g), ObjectMeta: clusterMeta("obj")}
		}},
		{"Role", "roles", "rbac.authorization.k8s.io", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &rbac.Role{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"RoleBinding", "rolebindings", "rbac.authorization.k8s.io", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &rbac.RoleBinding{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"Service", "services", "", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &apiCoreV1.Service{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"ServiceAccount", "serviceaccounts", "", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &apiCoreV1.ServiceAccount{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"Secret", "secrets", "", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &apiCoreV1.Secret{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"PersistentVolumeClaim", "persistentvolumeclaims", "", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &apiCoreV1.PersistentVolumeClaim{TypeMeta: tm(g), ObjectMeta: meta("obj")}
		}},
		{"ValidatingWebhookConfiguration", "validatingwebhookconfigurations", "admissionregistration.k8s.io", "v1", func(g schema.GroupVersionKind) runtime.Object {
			return &admissionregistration.ValidatingWebhookConfiguration{TypeMeta: tm(g), ObjectMeta: clusterMeta("obj")}
		}},
	}
}

func TestResourceDelete(t *testing.T) {
	boom := errors.New("boom")
	scenarios := []struct {
		name    string
		present bool
		// reactor error returned by the API server for delete calls, if any.
		apiErr  func(resource string) error
		wantErr bool
	}{
		{name: "absent is success", present: false},
		{name: "present is deleted", present: true},
		{
			name:    "explicit not found is success",
			present: true,
			apiErr: func(resource string) error {
				return apiErrors.NewNotFound(schema.GroupResource{Resource: resource}, "obj")
			},
		},
		{
			name:    "forbidden still propagates",
			present: true,
			apiErr: func(resource string) error {
				return apiErrors.NewForbidden(schema.GroupResource{Resource: resource}, "obj", boom)
			},
			wantErr: true,
		},
	}

	for _, tc := range deleteCases() {
		for _, sc := range scenarios {
			t.Run(tc.kind+"/"+sc.name, func(t *testing.T) {
				gvk := schema.GroupVersionKind{Group: tc.group, Version: tc.version, Kind: tc.kind}
				obj := tc.build(gvk)

				var seed []runtime.Object
				if sc.present {
					seed = append(seed, obj.DeepCopyObject())
				}
				clt := fake.NewSimpleClientset(seed...)
				if sc.apiErr != nil {
					clt.PrependReactor("delete", tc.resource, func(k8stesting.Action) (bool, runtime.Object, error) {
						return true, nil, sc.apiErr(tc.resource)
					})
				}

				c := &K8s{clt: clt, ctx: context.Background()}
				err := c.ResourceDelete([]Resource{{FileName: "1_test.yaml", Objects: []runtime.Object{obj}}})

				if sc.wantErr {
					if err == nil {
						t.Fatal("expected an error, got nil")
					}
					if !apiErrors.IsForbidden(err) {
						t.Fatalf("error does not wrap the API error: %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if sc.present && sc.apiErr == nil {
					deleted := false
					for _, a := range clt.Actions() {
						if a.GetVerb() == "delete" && a.GetResource().Resource == tc.resource {
							deleted = true
						}
					}
					if !deleted {
						t.Fatal("expected a delete call against the API")
					}
				}
			})
		}
	}
}
