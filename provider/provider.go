// Package provider implements a Pulumi provider for the Sensu Go API.
package provider

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/common/tokens"
)

// Name is the name of the Pulumi package.
const Name = "sensu"

// Version is set when the provider is built.
var Version = "0.0.1-dev"

// Config is the configuration of the provider. Each field can also be set with an environment variable.
type Config struct {
	APIURL                *string `pulumi:"apiUrl,optional"`
	APIKey                *string `pulumi:"apiKey,optional" provider:"secret"`
	Username              *string `pulumi:"username,optional"`
	Password              *string `pulumi:"password,optional" provider:"secret"`
	Namespace             *string `pulumi:"namespace,optional"`
	TrustedCAFile         *string `pulumi:"trustedCaFile,optional"`
	InsecureSkipTLSVerify *bool   `pulumi:"insecureSkipTlsVerify,optional"`

	client *client
}

func (c *Config) Annotate(a infer.Annotator) {
	a.Describe(&c.APIURL, "The URL of the Sensu backend API, such as https://sensu.example.com:8080. "+
		"It can also be set with SENSU_API_URL.")
	a.Describe(&c.APIKey, "An API key to authenticate with. Use it instead of username and password. "+
		"It can also be set with SENSU_API_KEY.")
	a.Describe(&c.Username, "The username to authenticate with. It can also be set with SENSU_USERNAME.")
	a.Describe(&c.Password, "The password to authenticate with. It can also be set with SENSU_PASSWORD.")
	a.Describe(&c.Namespace, "The namespace for resources that do not set one. It defaults to default, and can "+
		"also be set with SENSU_NAMESPACE.")
	a.Describe(&c.TrustedCAFile, "A PEM file of certificate authorities to trust for the API's TLS certificate, in "+
		"addition to the system's. It can also be set with SENSU_TRUSTED_CA_FILE.")
	a.Describe(&c.InsecureSkipTLSVerify, "Do not verify the API's TLS certificate. Use it only for tests. "+
		"It can also be set with SENSU_INSECURE_SKIP_TLS_VERIFY.")
}

// Configure makes the API client. A value that the configuration does not set comes from its environment variable.
// The environment variables are not defaults in the schema, because Pulumi would then keep their values in the inputs
// of the provider in the state: the API key, and a URL and a CA file that can differ on each machine.
func (c *Config) Configure(context.Context) error {
	insecure := false
	if c.InsecureSkipTLSVerify != nil {
		insecure = *c.InsecureSkipTLSVerify
	} else if v := os.Getenv("SENSU_INSECURE_SKIP_TLS_VERIFY"); v != "" {
		var err error
		if insecure, err = strconv.ParseBool(v); err != nil {
			return errors.New("SENSU_INSECURE_SKIP_TLS_VERIFY must be true or false")
		}
	}
	apiURL := valueOrEnv(c.APIURL, "SENSU_API_URL")
	if apiURL == "" {
		return errors.New("set sensu:apiUrl, or SENSU_API_URL, to the URL of the Sensu backend API")
	}
	client, err := newClient(clientOptions{
		apiURL:                apiURL,
		apiKey:                valueOrEnv(c.APIKey, "SENSU_API_KEY"),
		username:              valueOrEnv(c.Username, "SENSU_USERNAME"),
		password:              valueOrEnv(c.Password, "SENSU_PASSWORD"),
		trustedCAFile:         valueOrEnv(c.TrustedCAFile, "SENSU_TRUSTED_CA_FILE"),
		insecureSkipTLSVerify: insecure,
	})
	if err != nil {
		return err
	}
	c.client = client
	return nil
}

// diffConfig makes a change to the configuration an update of the provider, and not a replacement, which would replace
// each of its resources. Only a change to the namespace replaces the provider, as the namespace is part of the ID of
// each resource that does not set its own. The other inputs set only how the provider connects to Sensu, or are the
// version of the provider.
//
// It compares the inputs themselves. The DiffConfig of infer replaces the provider on any change
// (https://github.com/pulumi/pulumi-go-provider/issues/409), and does not see a field that the old state does not set.
func diffConfig(_ context.Context, req p.DiffRequest) (p.DiffResponse, error) {
	// The state of a provider is its checked inputs
	olds, news := req.State, req.Inputs
	keys := map[string]bool{}
	for key := range olds.Keys() {
		keys[key] = true
	}
	for key := range news.Keys() {
		keys[key] = true
	}
	diffs := map[string]p.PropertyDiff{}
	for key := range keys {
		old, new := olds.Get(key), news.Get(key)
		if strings.HasPrefix(key, "__") || old.Equals(new) {
			continue
		}
		kind := p.Update
		switch {
		case old.IsNull():
			kind = p.Add
		case new.IsNull():
			kind = p.Delete
		}
		if key == "namespace" {
			kind = map[p.DiffKind]p.DiffKind{p.Add: p.AddReplace, p.Update: p.UpdateReplace, p.Delete: p.DeleteReplace}[kind]
		}
		diffs[key] = p.PropertyDiff{Kind: kind, InputDiff: true}
	}
	return p.DiffResponse{HasChanges: len(diffs) > 0, DetailedDiff: diffs}, nil
}

func (c Config) namespace() string {
	if ns := valueOrEnv(c.Namespace, "SENSU_NAMESPACE"); ns != "" {
		return ns
	}
	return "default"
}

func valueOrEnv(v *string, env string) string {
	if v != nil && *v != "" {
		return *v
	}
	return os.Getenv(env)
}

// New returns the provider.
func New() (p.Provider, error) {
	provider, err := infer.NewProviderBuilder().
		WithDisplayName("Sensu").
		WithDescription("Manage the configuration of Sensu Go: checks, handlers, filters, entities, RBAC and more.").
		WithKeywords("sensu", "monitoring", "observability", "category/monitoring", "kind/native").
		WithHomepage("https://github.com/karlvr/pulumi-sensu").
		WithRepository("https://github.com/karlvr/pulumi-sensu").
		WithPublisher("Karl von Randow").
		WithLicense("Apache-2.0").
		WithPluginDownloadURL("github://api.github.com/karlvr").
		WithLanguageMap(languages()).
		WithConfig(infer.Config(&Config{})).
		WithResources(resources()...).
		WithModuleMap(map[tokens.ModuleName]tokens.ModuleName{"provider": "index"}).
		Build()
	if err != nil {
		return p.Provider{}, err
	}
	provider.DiffConfig = diffConfig
	return provider, nil
}

// languages is the configuration of each language SDK.
func languages() map[string]any {
	return map[string]any{
		"nodejs": map[string]any{
			"packageName":          "pulumi-sensu",
			"respectSchemaVersion": true,
		},
		"python": map[string]any{
			"packageName":          "pulumi_sensu",
			"respectSchemaVersion": true,
			"pyproject":            map[string]any{"enabled": true},
		},
		"go": map[string]any{
			"importBasePath":                 "github.com/karlvr/pulumi-sensu/sdk/go/sensu",
			"generateResourceContainerTypes": true,
			"respectSchemaVersion":           true,
		},
		"csharp": map[string]any{
			"rootNamespace":        "KarlVR.Pulumi",
			"respectSchemaVersion": true,
			"packageReferences":    map[string]any{"Pulumi": "3.*"},
		},
	}
}

func resources() []infer.InferredResource {
	return []infer.InferredResource{
		infer.Resource(&ApiKey{}),
		infer.Resource(&Asset{}),
		infer.Resource(&Check{}),
		infer.Resource(&ClusterRole{}),
		infer.Resource(&ClusterRoleBinding{}),
		infer.Resource(&Entity{}),
		infer.Resource(&EventFilter{}),
		infer.Resource(&Handler{}),
		infer.Resource(&Hook{}),
		infer.Resource(&Mutator{}),
		infer.Resource(&Namespace{}),
		infer.Resource(&Pipeline{}),
		infer.Resource(&Role{}),
		infer.Resource(&RoleBinding{}),
		infer.Resource(&Silenced{}),
		infer.Resource(&SumoLogicMetricsHandler{}),
		infer.Resource(&TcpStreamHandler{}),
		infer.Resource(&Tessen{}),
		infer.Resource(&User{}),
	}
}
