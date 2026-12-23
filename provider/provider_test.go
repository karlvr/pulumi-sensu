package provider

import (
	"encoding/json"
	"reflect"
	"testing"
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
