package kployconfig

import (
	"errors"
	"strings"
	"testing"
)

func TestLoad_MinimalValid(t *testing.T) {
	cfg, err := Load([]byte("project: myapp\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Project != "myapp" {
		t.Errorf("got %q, want myapp", cfg.Project)
	}
	if cfg.Preview != nil {
		t.Errorf("preview should be nil when absent")
	}
}

func TestLoad_FullValid(t *testing.T) {
	data := []byte(`
project: myapp
admins:
  - you@example.com
hostname:
  template: '{{ .App }}-{{ .Env }}.bitcomplete.dev'
preview:
  enabled: true
  template: development
  imageTagPattern: 'pr-{number}-{sha7}'
  ingress:
    - service: { name: app, port: 3000 }
    - service: { name: partykit, port: 1999, hostnameSuffix: '-ws' }
  inheritSecrets:
    - preview-shared-tokens
  generatedSecrets:
    - AUTH_SECRET
  resourceQuota:
    requests: { cpu: 500m, memory: 512Mi }
`)
	cfg, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Preview == nil || !cfg.Preview.Enabled {
		t.Fatal("preview should be enabled")
	}
	if len(cfg.Preview.Ingress) != 2 {
		t.Errorf("got %d ingress entries, want 2", len(cfg.Preview.Ingress))
	}
	if cfg.Preview.ResourceQuota == nil || cfg.Preview.ResourceQuota.Requests.CPU != "500m" {
		t.Errorf("resourceQuota.requests.cpu missing or wrong")
	}
}

func TestLoad_UnknownField_Rejected(t *testing.T) {
	// "namespace" is not a top-level field; KnownFields(true) should
	// reject typos rather than silently dropping them.
	data := []byte("project: myapp\nnamespace: oops\n")
	_, err := Load(data)
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
}

func TestLoad_MalformedYAML(t *testing.T) {
	data := []byte("project: myapp\n  bad: indent\n")
	_, err := Load(data)
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !strings.Contains(err.Error(), "parsing kploy.yaml") {
		t.Errorf("expected wrapped parse error, got: %v", err)
	}
}

func TestLoad_ValidYAMLInvalidSchema(t *testing.T) {
	// Parses fine, but project name violates the regex.
	data := []byte("project: BadName\n")
	_, err := Load(data)
	if err == nil {
		t.Fatal("expected validation error")
	}
	var verrs ValidationErrors
	if !errors.As(err, &verrs) {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}
}
