package kployconfig

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"text/template"
)

// DefaultHostnameTemplate is used when cfg.Hostname.Template is unset.
// Renders foo.bitcomplete.dev for env=prod, foo-<env>.bitcomplete.dev
// otherwise. The PR-number context is available via .PullRequestNumber
// for projects that want to embed it explicitly.
const DefaultHostnameTemplate = `{{ if eq .Env "prod" }}{{ .App }}.bitcomplete.dev{{ else }}{{ .App }}-{{ .Env }}.bitcomplete.dev{{ end }}`

const dnsMaxLength = 253

// rfc1123HostnameLabel: one DNS label (no dots), lowercase, optionally
// with internal dashes. Same shape as k8sNameRE but allows leading
// digits — DNS labels do; k8s resource names don't.
var rfc1123HostnameLabel = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

type HostnameContext struct {
	App               string
	Env               string
	PullRequestNumber int
}

// RenderHostname produces the hostname for cfg at the given env and PR
// number. Uses DefaultHostnameTemplate when cfg.Hostname.Template is
// unset. The result is validated as RFC 1123 + within the 253-char
// DNS limit + free of literal '*'.
func RenderHostname(cfg *Config, env string, prNumber int) (string, error) {
	if cfg == nil {
		return "", errors.New("nil config")
	}
	tmplStr := DefaultHostnameTemplate
	if cfg.Hostname != nil && cfg.Hostname.Template != "" {
		tmplStr = cfg.Hostname.Template
	}

	tmpl, err := template.New("hostname").Parse(tmplStr)
	if err != nil {
		return "", fmt.Errorf("invalid template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, HostnameContext{
		App:               cfg.Project,
		Env:               env,
		PullRequestNumber: prNumber,
	}); err != nil {
		return "", fmt.Errorf("template execution: %w", err)
	}

	hostname := buf.String()
	if err := validateRenderedHostname(hostname); err != nil {
		return "", err
	}
	return hostname, nil
}

func validateRenderedHostname(h string) error {
	if h == "" {
		return errors.New("empty hostname")
	}
	if strings.ContainsRune(h, '*') {
		return errors.New("hostname contains literal '*'")
	}
	if len(h) > dnsMaxLength {
		return fmt.Errorf("hostname too long: %d chars (max %d)", len(h), dnsMaxLength)
	}
	for _, label := range strings.Split(h, ".") {
		if !rfc1123HostnameLabel.MatchString(label) {
			return fmt.Errorf("invalid DNS label %q", label)
		}
	}
	return nil
}

type IngressHostname struct {
	Hostname    string `json:"hostname"`
	ServiceName string `json:"serviceName"`
	ServicePort int    `json:"servicePort"`
}

// RenderPreviewIngress expands cfg.Preview.Ingress[] into one
// IngressHostname per entry, using env "pr-<N>" as the base hostname.
// HostnameSuffix is applied to the first DNS label (the subdomain).
// Returns nil if preview envs are disabled or the preview block is absent.
func RenderPreviewIngress(cfg *Config, prNumber int) ([]IngressHostname, error) {
	if cfg == nil {
		return nil, errors.New("nil config")
	}
	if cfg.Preview == nil || !cfg.Preview.Enabled {
		return nil, nil
	}

	env := fmt.Sprintf("pr-%d", prNumber)
	base, err := RenderHostname(cfg, env, prNumber)
	if err != nil {
		return nil, err
	}

	out := make([]IngressHostname, 0, len(cfg.Preview.Ingress))
	for i, ing := range cfg.Preview.Ingress {
		// Insert HostnameSuffix immediately after the first DNS label —
		// e.g. "foo-pr-42.bitcomplete.dev" + "-ws" = "foo-pr-42-ws.bitcomplete.dev".
		h := base
		if suffix := ing.Service.HostnameSuffix; suffix != "" {
			if dot := strings.IndexByte(base, '.'); dot >= 0 {
				h = base[:dot] + suffix + base[dot:]
			} else {
				h = base + suffix
			}
		}
		if err := validateRenderedHostname(h); err != nil {
			return nil, fmt.Errorf("preview.ingress[%d]: %w", i, err)
		}
		out = append(out, IngressHostname{
			Hostname:    h,
			ServiceName: ing.Service.Name,
			ServicePort: ing.Service.Port,
		})
	}
	return out, nil
}
