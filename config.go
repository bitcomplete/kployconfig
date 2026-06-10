package kployconfig

type Config struct {
	Project  string    `yaml:"project"`
	Admins   []string  `yaml:"admins,omitempty"`
	Hostname *Hostname `yaml:"hostname,omitempty"`
	Preview  *Preview  `yaml:"preview,omitempty"`
}

type Hostname struct {
	Template string `yaml:"template"`
}

type Preview struct {
	Enabled          bool           `yaml:"enabled"`
	Template         string         `yaml:"template"`
	ImageTagPattern  string         `yaml:"imageTagPattern,omitempty"`
	Ingress          []IngressEntry `yaml:"ingress,omitempty"`
	InheritSecrets   []string       `yaml:"inheritSecrets,omitempty"`
	GeneratedSecrets []string       `yaml:"generatedSecrets,omitempty"`
	ResourceQuota    *ResourceQuota `yaml:"resourceQuota,omitempty"`
}

type IngressEntry struct {
	Service ServiceRef `yaml:"service"`
}

type ServiceRef struct {
	Name string `yaml:"name"`
	Port int    `yaml:"port"`
	// HostnameSuffix is appended to the first DNS label of the
	// rendered hostname — e.g. "foo-pr-1.bitcomplete.dev" with
	// suffix "-ws" becomes "foo-pr-1-ws.bitcomplete.dev".
	HostnameSuffix string `yaml:"hostnameSuffix,omitempty"`
}

type ResourceQuota struct {
	Requests ResourceList `yaml:"requests,omitempty"`
}

type ResourceList struct {
	// CPU and Memory are raw Kubernetes resource strings
	// (e.g. "500m", "512Mi") — not parsed here; Crossplane
	// validates them at apply time.
	CPU    string `yaml:"cpu,omitempty"`
	Memory string `yaml:"memory,omitempty"`
}
