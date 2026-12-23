package provider

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/blang/semver"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/integration"
	presource "github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/property"
)

// argTypes are the inputs and state of each resource.
var argTypes = []any{
	ApiKeyArgs{}, ApiKeyState{}, AssetArgs{}, CheckArgs{}, ClusterRoleArgs{}, ClusterRoleBindingArgs{}, EntityArgs{},
	EventFilterArgs{}, HandlerArgs{}, HookArgs{}, MutatorArgs{}, NamespaceArgs{}, PipelineArgs{}, RoleArgs{},
	RoleBindingArgs{}, SilencedArgs{}, SumoLogicMetricsHandlerArgs{}, TcpStreamHandlerArgs{}, TessenArgs{}, UserArgs{},
}

// The Pulumi SDK reads json tags as names of properties, so the inputs must not have them.
func TestNoJSONTags(t *testing.T) {
	seen := map[reflect.Type]bool{}
	var check func(reflect.Type)
	check = func(typ reflect.Type) {
		for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Map {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct || seen[typ] {
			return
		}
		seen[typ] = true
		for f := range typ.Fields() {
			if _, ok := f.Tag.Lookup("json"); ok {
				t.Errorf("%s.%s has a json tag. Use a sensu tag.", typ.Name(), f.Name)
			}
			check(f.Type)
		}
	}
	for _, a := range argTypes {
		check(reflect.TypeOf(a))
	}
}

func ptr[T any](v T) *T { return &v }

func TestWireRoundTrip(t *testing.T) {
	in := CheckArgs{
		Metadata:      Metadata{Name: "cpu", Namespace: ptr("default"), Labels: map[string]string{"team": "ops"}},
		Command:       "check-cpu",
		Interval:      ptr(60),
		Publish:       ptr(false),
		Subscriptions: []string{"linux"},
		CheckHooks:    []CheckHook{{Type: "non-zero", Hooks: []string{"ps"}}},
		ProxyRequests: &ProxyRequests{Splay: ptr(true)},
	}
	body := (&CheckArgs{}).kind().encode(in.wireMetadata(), &in)
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"check_hooks":[{"non-zero":["ps"]}],"command":"check-cpu","interval":60,` +
		`"metadata":{"name":"cpu","namespace":"default","labels":{"team":"ops"}},"proxy_requests":{"splay":true},` +
		`"publish":false,"subscriptions":["linux"]}`
	if string(data) != want {
		t.Errorf("encode:\n got %s\nwant %s", data, want)
	}

	var out CheckArgs
	meta, err := (&CheckArgs{}).kind().decode(data, &out)
	if err != nil {
		t.Fatal(err)
	}
	out.setWireMetadata(meta)
	if !reflect.DeepEqual(in, out) {
		t.Errorf("decode:\n got %+v\nwant %+v", out, in)
	}
}

func TestWrappedEncoding(t *testing.T) {
	in := TcpStreamHandlerArgs{Metadata: Metadata{Name: "tcp", Namespace: ptr("ops")}, Address: "127.0.0.1:4242"}
	data, err := json.Marshal((&TcpStreamHandlerArgs{}).kind().encode(in.wireMetadata(), &in))
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"type":"TCPStreamHandler","api_version":"pipeline/v1","metadata":{"name":"tcp","namespace":"ops"},` +
		`"spec":{"address":"127.0.0.1:4242"}}`
	if string(data) != want {
		t.Errorf("got %s\nwant %s", data, want)
	}
	if got := in.kind().itemPath("ops", "tcp"); got != "/api/enterprise/pipeline/v1/namespaces/ops/tcp-stream-handlers/tcp" {
		t.Errorf("path %s", got)
	}
}

func TestNormalize(t *testing.T) {
	// What Sensu returns for a check whose inputs set only command, interval and publish
	var current CheckArgs
	if err := fromWire([]byte(`{"command":"x","interval":60,"publish":false,"handlers":[],"timeout":0,
		"proxy_requests":{"entity_attributes":[],"splay":false,"splay_coverage":0},
		"output_metric_thresholds":[{"name":"m","null_status":0,"thresholds":[{"status":1}]}]}`), &current); err != nil {
		t.Fatal(err)
	}
	old := CheckArgs{Command: "x", Interval: ptr(60), Publish: ptr(false)}
	normalize(&current, &old)
	want := CheckArgs{
		Command: "x", Interval: ptr(60), Publish: ptr(false),
		OutputMetricThresholds: []MetricThreshold{{Name: "m", Thresholds: []MetricThresholdRule{{Status: 1}}}},
	}
	if !reflect.DeepEqual(current, want) {
		t.Errorf("got %+v\nwant %+v", current, want)
	}
}

func TestNormalizeComputed(t *testing.T) {
	current := SilencedArgs{Subscription: ptr("linux"), Begin: ptr(1700000000), Expire: ptr(-1)}
	normalize(&current, &SilencedArgs{Subscription: ptr("linux")})
	if current.Begin != nil || current.Expire != nil {
		t.Errorf("computed fields were kept: %+v", current)
	}
	current = SilencedArgs{Subscription: ptr("linux"), Expire: ptr(600)}
	normalize(&current, &SilencedArgs{Subscription: ptr("linux"), Expire: ptr(300)})
	if current.Expire == nil || *current.Expire != 600 {
		t.Errorf("a change to a computed field that the inputs set was lost: %+v", current)
	}
}

func TestSilencedName(t *testing.T) {
	for _, tc := range []struct {
		sub, check *string
		want       string
	}{{ptr("linux"), ptr("cpu"), "linux:cpu"}, {ptr("linux"), nil, "linux:*"}, {nil, ptr("cpu"), "*:cpu"}} {
		s := SilencedArgs{Subscription: tc.sub, Check: tc.check}
		if got := s.wireMetadata().Name; got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}

func TestParseID(t *testing.T) {
	k := (&CheckArgs{}).kind()
	if ns, name, err := k.parseID("default/cpu"); err != nil || ns != "default" || name != "cpu" {
		t.Errorf("parseID: %q %q %v", ns, name, err)
	}
	if _, _, err := k.parseID("cpu"); err == nil {
		t.Error("parseID accepted an ID without a namespace")
	}
	if _, _, err := (&ClusterRoleArgs{}).kind().parseID("ops/admin"); err == nil {
		t.Error("parseID accepted a namespace for a cluster role")
	}
}

// Pulumi keeps the checked config of the provider in the state, and replaces each resource of the provider when the
// provider is replaced. So the config must not take values from the environment, and only a change to the namespace
// may replace the provider.
func TestConfig(t *testing.T) {
	t.Setenv("SENSU_API_URL", "https://127.0.0.1:48080")
	t.Setenv("SENSU_API_KEY", "key")
	t.Setenv("SENSU_NAMESPACE", "ops")
	t.Setenv("SENSU_TRUSTED_CA_FILE", "/tmp/ca.pem")
	// Each check gets a new provider, as infer keeps the fields of the config from an earlier CheckConfig
	server := func() integration.Server {
		prov, err := New()
		if err != nil {
			t.Fatal(err)
		}
		s, err := integration.NewServer(t.Context(), Name, semver.MustParse("0.1.1"), integration.WithProvider(prov))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	urn := presource.URN("urn:pulumi:test::test::pulumi:providers:sensu::default")
	inputs := func(values map[string]string) property.Map {
		m := map[string]property.Value{"version": property.New("0.1.1")}
		for k, v := range values {
			m[k] = property.New(v)
		}
		return property.NewMap(m)
	}
	check := func(s integration.Server, news property.Map) property.Map {
		resp, err := s.CheckConfig(p.CheckRequest{Urn: urn, Inputs: news})
		if err != nil || len(resp.Failures) > 0 {
			t.Fatalf("CheckConfig: %v %v", err, resp.Failures)
		}
		return resp.Inputs
	}
	// The engine adds the version to the checked inputs
	diff := func(olds, news property.Map) (changes, replaces []string) {
		s := server()
		checked := check(s, news).Set("version", news.Get("version"))
		resp, err := s.DiffConfig(p.DiffRequest{Urn: urn, State: olds, OldInputs: olds, Inputs: checked})
		if err != nil {
			t.Fatalf("DiffConfig: %v", err)
		}
		for k, d := range resp.DetailedDiff {
			changes = append(changes, k)
			if d.Kind == p.AddReplace || d.Kind == p.UpdateReplace || d.Kind == p.DeleteReplace {
				replaces = append(replaces, k)
			}
		}
		slices.Sort(changes)
		slices.Sort(replaces)
		return changes, replaces
	}

	checked := check(server(), inputs(nil))
	for _, key := range []string{"apiUrl", "apiKey", "namespace", "trustedCaFile"} {
		if _, ok := checked.GetOk(key); ok {
			t.Errorf("CheckConfig took %s from the environment", key)
		}
	}

	// The state of a provider that pulumi import made has only the version and the download URL
	olds := inputs(nil).Set("__internal", property.New(property.NewMap(map[string]property.Value{
		"pluginDownloadURL": property.New("github://api.github.com/karlvr"),
	})))
	for _, tc := range []struct {
		name              string
		news              property.Map
		changes, replaces []string
	}{
		{"same", inputs(nil), nil, nil},
		{"connection", inputs(map[string]string{"apiUrl": "https://sensu.example.com:8080", "trustedCaFile": "/ca.pem"}),
			[]string{"apiUrl", "trustedCaFile"}, nil},
		{"version", property.NewMap(map[string]property.Value{"version": property.New("0.1.2")}), []string{"version"}, nil},
		{"namespace", inputs(map[string]string{"namespace": "ops"}), []string{"namespace"}, []string{"namespace"}},
	} {
		changes, replaces := diff(olds, tc.news)
		if !slices.Equal(changes, tc.changes) || !slices.Equal(replaces, tc.replaces) {
			t.Errorf("%s: changes %v and replaces %v, want %v and %v", tc.name, changes, replaces, tc.changes, tc.replaces)
		}
	}
}

// Asset names from Bonsai have a slash, which must stay escaped in the URL
func TestURLKeepsEscapedNames(t *testing.T) {
	c, err := newClient(clientOptions{apiURL: "https://sensu.example.com:8080/", apiKey: "key"})
	if err != nil {
		t.Fatal(err)
	}
	path := (&AssetArgs{}).kind().itemPath("default", "karlvr/sensu-plugins-disk-checks")
	const want = "https://sensu.example.com:8080/api/core/v2/namespaces/default/assets/karlvr%2Fsensu-plugins-disk-checks"
	if got := c.url(path); got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
}
