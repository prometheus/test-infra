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

package gke

import (
	"path/filepath"
	"testing"

	"cloud.google.com/go/container/apiv1/containerpb"
	yamlGo "gopkg.in/yaml.v2"

	"github.com/prometheus/test-infra/pkg/provider"
)

func TestNodesGKEManifestUnmarshal(t *testing.T) {
	manifest := filepath.Join("..", "..", "..", "prombench", "manifests", "prombench", "nodes_gke.yaml")
	vars := map[string]string{
		"ZONE":           "europe-west3-a",
		"GKE_PROJECT_ID": "test-project",
		"CLUSTER_NAME":   "test-infra",
		"PR_NUMBER":      "12345",
	}

	resources, err := provider.DeploymentsParse([]string{manifest}, vars)
	if err != nil {
		t.Fatalf("DeploymentsParse failed: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("expected 1 parsed resource, got %d", len(resources))
	}

	req := &containerpb.CreateClusterRequest{}
	if err := yamlGo.UnmarshalStrict(resources[0].Content, req); err != nil {
		t.Fatalf("UnmarshalStrict failed: %v", err)
	}

	if got := clusterName(req); got != "projects/test-project/locations/europe-west3-a/clusters/test-infra" {
		t.Errorf("unexpected cluster name: %q", got)
	}
	if got := len(req.Cluster.NodePools); got != 2 {
		t.Fatalf("expected 2 node pools, got %d", got)
	}

	promPool := req.Cluster.NodePools[0]
	if promPool.Name != "prometheus-12345" {
		t.Errorf("unexpected pool name: %q", promPool.Name)
	}
	cfg := promPool.Config
	if cfg.MachineType != "n2-highmem-8" {
		t.Errorf("expected machinetype n2-highmem-8, got %q", cfg.MachineType)
	}
	if cfg.MinCpuPlatform != "Intel Ice Lake" {
		t.Errorf("expected mincpuplatform Intel Ice Lake, got %q", cfg.MinCpuPlatform)
	}
	if cfg.LocalSsdCount != 1 {
		t.Errorf("expected localssdcount 1, got %d", cfg.LocalSsdCount)
	}
	if cfg.AdvancedMachineFeatures == nil || cfg.AdvancedMachineFeatures.GetThreadsPerCore() != 1 {
		t.Errorf("expected threadsPerCore=1, got %+v", cfg.AdvancedMachineFeatures)
	}
	if len(cfg.Taints) != 1 {
		t.Fatalf("expected 1 taint, got %d", len(cfg.Taints))
	}
	taint := cfg.Taints[0]
	if taint.Key != "isolation" || taint.Value != "prometheus" || taint.Effect != containerpb.NodeTaint_NO_SCHEDULE {
		t.Errorf("unexpected taint: %+v", taint)
	}
}

func TestNormalizeParent(t *testing.T) {
	for _, tc := range []struct{ manifest, want string }{
		{"projectid: old\nzone: us-east1-b", "projects/old/locations/us-east1-b"},
		{"parent: projects/new/locations/us-east1\nprojectid: old\nzone: us-east1-b", "projects/new/locations/us-east1"},
	} {
		req := &containerpb.CreateClusterRequest{}
		if err := yamlGo.UnmarshalStrict([]byte(tc.manifest), req); err != nil {
			t.Fatal(err)
		}
		normalizeParent(req)
		if req.Parent != tc.want {
			t.Errorf("got parent %q, want %q", req.Parent, tc.want)
		}
	}
}
