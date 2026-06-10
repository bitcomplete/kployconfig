package kployconfig

import (
	"strings"
	"testing"
)

func TestRenderHostname_DefaultTemplate(t *testing.T) {
	cfg := &Config{Project: "myapp"}
	tests := []struct {
		env  string
		want string
	}{
		{"prod", "myapp.bitcomplete.dev"},
		{"development", "myapp-development.bitcomplete.dev"},
		{"pr-42", "myapp-pr-42.bitcomplete.dev"},
	}
	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			got, err := RenderHostname(cfg, tt.env, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRenderHostname_OverrideTemplate(t *testing.T) {
	cfg := &Config{
		Project: "myapp",
		Hostname: &Hostname{
			Template: `{{ .App }}-{{ .Env }}.example.com`,
		},
	}
	got, err := RenderHostname(cfg, "pr-7", 7)
	if err != nil {
		t.Fatal(err)
	}
	if want := "myapp-pr-7.example.com"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderHostname_TooLong(t *testing.T) {
	cfg := &Config{
		Project: "myapp",
		Hostname: &Hostname{
			Template: "{{ .App }}-" + strings.Repeat("x", 260) + ".bitcomplete.dev",
		},
	}
	_, err := RenderHostname(cfg, "prod", 0)
	if err == nil || !strings.Contains(err.Error(), "too long") {
		t.Fatalf("expected too-long error, got: %v", err)
	}
}

func TestRenderHostname_LiteralAsterisk(t *testing.T) {
	cfg := &Config{
		Project:  "myapp",
		Hostname: &Hostname{Template: "*.bitcomplete.dev"},
	}
	_, err := RenderHostname(cfg, "prod", 0)
	if err == nil || !strings.Contains(err.Error(), "'*'") {
		t.Fatalf("expected literal '*' error, got: %v", err)
	}
}

func TestRenderPreviewIngress_NoSuffix(t *testing.T) {
	cfg := &Config{
		Project: "myapp",
		Preview: &Preview{
			Enabled: true,
			Ingress: []IngressEntry{
				{Service: ServiceRef{Name: "app", Port: 3000}},
			},
		},
	}
	out, err := RenderPreviewIngress(cfg, 42)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("got %d entries, want 1", len(out))
	}
	if want := "myapp-pr-42.bitcomplete.dev"; out[0].Hostname != want {
		t.Errorf("got %q, want %q", out[0].Hostname, want)
	}
}

func TestRenderPreviewIngress_WithSuffix(t *testing.T) {
	cfg := &Config{
		Project: "myapp",
		Preview: &Preview{
			Enabled: true,
			Ingress: []IngressEntry{
				{Service: ServiceRef{Name: "app", Port: 3000}},
				{Service: ServiceRef{Name: "partykit", Port: 1999, HostnameSuffix: "-ws"}},
			},
		},
	}
	out, err := RenderPreviewIngress(cfg, 42)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("got %d, want 2", len(out))
	}
	if got, want := out[0].Hostname, "myapp-pr-42.bitcomplete.dev"; got != want {
		t.Errorf("[0] got %q, want %q", got, want)
	}
	if got, want := out[1].Hostname, "myapp-pr-42-ws.bitcomplete.dev"; got != want {
		t.Errorf("[1] got %q, want %q", got, want)
	}
}

func TestRenderPreviewIngress_Disabled(t *testing.T) {
	cfg := &Config{
		Project: "myapp",
		Preview: &Preview{Enabled: false},
	}
	out, err := RenderPreviewIngress(cfg, 1)
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		t.Errorf("expected nil, got %v", out)
	}
}

func TestRenderPreviewIngress_NoPreviewBlock(t *testing.T) {
	cfg := &Config{Project: "myapp"}
	out, err := RenderPreviewIngress(cfg, 1)
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		t.Errorf("expected nil, got %v", out)
	}
}
