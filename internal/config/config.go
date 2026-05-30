// Package config resolves which cluster capview targets, in priority order:
//
//  1. --kubeconfig / --context command-line flags (highest)
//  2. KUBECONFIG / CAPVIEW_CONTEXT environment variables
//  3. a saved cluster from ~/.capview.yaml (selected by --cluster NAME)
//  4. default kube resolution (~/.kube/config, current-context)
//
// This is what makes the tool portable: to point at a different cluster you
// change an address/kubeconfig — never the source.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"sigs.k8s.io/yaml"
)

// Resolved is the final connection target handed to the collector.
type Resolved struct {
	KubeconfigPath string // "" = default resolution
	Context        string // "" = current-context
	ClusterLabel   string // human label for the header (saved name, or context)
}

// File is the on-disk schema of ~/.capview.yaml. Optional — absent file is fine.
//
//	default: homelab
//	clusters:
//	  homelab:
//	    kubeconfig: /home/devops/.kube/config
//	    context: default
//	  prod-eu:
//	    kubeconfig: /home/devops/.kube/prod-eu.yaml
//	    context: prod-eu-admin
type File struct {
	Default  string                   `json:"default,omitempty"`
	Clusters map[string]SavedCluster `json:"clusters,omitempty"`
}

// SavedCluster is one named entry in the config file.
type SavedCluster struct {
	Kubeconfig string `json:"kubeconfig,omitempty"`
	Context    string `json:"context,omitempty"`
}

// Flags carries the parsed command-line inputs.
type Flags struct {
	Kubeconfig string
	Context    string
	Cluster    string // name to look up in the config file
}

// DefaultConfigPath is ~/.capview.yaml (empty if HOME can't be found).
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".capview.yaml")
}

// Load reads the config file if present. A missing file is not an error.
func Load(path string) (File, error) {
	var f File
	if path == "" {
		return f, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return f, nil
	}
	if err != nil {
		return f, fmt.Errorf("read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return f, fmt.Errorf("parse %s: %w", path, err)
	}
	return f, nil
}

// Resolve applies the precedence rules and returns the final target.
func Resolve(flags Flags, file File) Resolved {
	r := Resolved{}

	// 3 (lowest first): saved cluster — flag --cluster, else file default.
	name := flags.Cluster
	if name == "" {
		name = file.Default
	}
	if name != "" {
		if sc, ok := file.Clusters[name]; ok {
			r.KubeconfigPath = sc.Kubeconfig
			r.Context = sc.Context
			r.ClusterLabel = name
		}
	}

	// 2: environment overrides the saved entry.
	if v := os.Getenv("KUBECONFIG"); v != "" {
		r.KubeconfigPath = v
	}
	if v := os.Getenv("CAPVIEW_CONTEXT"); v != "" {
		r.Context = v
	}

	// 1 (highest): explicit flags win over everything.
	if flags.Kubeconfig != "" {
		r.KubeconfigPath = flags.Kubeconfig
	}
	if flags.Context != "" {
		r.Context = flags.Context
	}

	if r.ClusterLabel == "" {
		if r.Context != "" {
			r.ClusterLabel = r.Context
		} else {
			r.ClusterLabel = "default-context"
		}
	}
	return r
}
