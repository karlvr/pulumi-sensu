package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/blang/semver"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/integration"
	presource "github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/property"
)

// The versions are as Bonsai has them, in the order of its API
func TestBonsaiVersions(t *testing.T) {
	fatigue := []string{"0.1.2", "0.1.3", "0.2.0", "0.2.1", "0.3.0", "0.3.1", "0.3.2", "0.4.0", "0.5.0", "0.6.2", "0.7.0",
		"0.8.0", "0.8.1", "v0.2.2"}
	for _, tc := range []struct {
		versions []string
		want     string
	}{
		{fatigue, "0.8.1"},
		{[]string{"0.3.0", "0.3.1", "0.4.0", "0.5.1", "0.5.2", "v0.1.0", "v0.1.1", "v0.2.1"}, "0.5.2"},
		{[]string{"0.1"}, "0.1"},
		// As in sensuctl, a prerelease can be the latest version
		{[]string{"1.9.0", "2.0.0-rc.1"}, "2.0.0-rc.1"},
		{[]string{"latest", "1.0.0"}, "1.0.0"},
	} {
		if got, ok := latestVersion(tc.versions); !ok || got != tc.want {
			t.Errorf("latestVersion(%v) = %q, want %q", tc.versions, got, tc.want)
		}
	}
	if _, ok := latestVersion([]string{"latest"}); ok {
		t.Error("latestVersion found a version in a list without one")
	}

	for _, tc := range []struct{ version, want string }{{"0.2.2", "v0.2.2"}, {"v0.8.1", "0.8.1"}, {"0.1.0", "0.1"}} {
		versions := append(fatigue, "0.1")
		if got, err := findVersion(versions, tc.version); err != nil || got != tc.want {
			t.Errorf("findVersion(%q) = %q, %v, want %q", tc.version, got, err, tc.want)
		}
	}
	if _, err := findVersion(fatigue, "0.9.0"); err == nil || !strings.Contains(err.Error(), "0.1.2, 0.1.3, 0.2.0") {
		t.Errorf("findVersion of a missing version: %v", err)
	}
	if _, err := findVersion(fatigue, "not a version"); err == nil {
		t.Error("findVersion accepted a version that does not parse")
	}
}

// fakeBonsai serves the versions 1.6.1 and 1.6.2 of sensu/sensu-slack-handler, and counts the requests. While down is
// true, it fails each request. The build of 1.6.1 has empty filters, as some assets in Bonsai have.
type fakeBonsai struct {
	requests atomic.Int32
	down     atomic.Bool
}

func (f *fakeBonsai) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.requests.Add(1)
	if f.down.Load() {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	const prefix = "/api/v1/assets/sensu/sensu-slack-handler"
	var body any
	switch r.URL.Path {
	case prefix:
		body = map[string]any{"versions": []any{map[string]any{"version": "1.6.1"}, map[string]any{"version": "1.6.2"}}}
	case prefix + "/1.6.1/release_asset_builds", prefix + "/1.6.2/release_asset_builds":
		version := strings.Split(r.URL.Path, "/")[6]
		filters := []any{"entity.system.os == 'linux'", "entity.system.arch == 'amd64'"}
		if version == "1.6.1" {
			filters = []any{}
		}
		body = map[string]any{
			"type": "Asset", "api_version": "core/v2",
			"metadata": map[string]any{"name": "sensu-slack-handler", "annotations": map[string]any{
				"io.sensu.bonsai.version": version, "io.sensu.bonsai.tier": "Community"}},
			"spec": map[string]any{"builds": []any{map[string]any{
				"url":     "https://assets.example.com/sensu-slack-handler_" + version + "_linux_amd64.tar.gz",
				"sha512":  "sha-" + version,
				"filters": filters,
			}}},
		}
	default:
		http.NotFound(w, r)
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

func TestAssetCheckBonsai(t *testing.T) {
	bonsai := &fakeBonsai{}
	srv := httptest.NewServer(bonsai)
	defer srv.Close()
	defer func(u string) { bonsaiURL = u }(bonsaiURL)
	bonsaiURL = srv.URL + "/api/v1/assets"

	prov, err := New()
	if err != nil {
		t.Fatal(err)
	}
	s, err := integration.NewServer(t.Context(), Name, semver.MustParse("0.1.1"), integration.WithProvider(prov))
	if err != nil {
		t.Fatal(err)
	}
	urn := presource.URN("urn:pulumi:test::test::sensu:index:Asset::slack")
	// check checks news with olds, and returns the checked inputs as plain values, the failures and the number of
	// requests to Bonsai
	check := func(olds, news property.Map) (map[string]any, []p.CheckFailure, int32) {
		before := bonsai.requests.Load()
		resp, err := s.Check(p.CheckRequest{Urn: urn, State: olds, Inputs: news})
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		return presource.ToResourcePropertyValue(property.New(resp.Inputs)).ObjectValue().Mappable(),
			resp.Failures, bonsai.requests.Load() - before
	}
	asset := func(bonsai map[string]property.Value, other map[string]property.Value) property.Map {
		m := map[string]property.Value{"name": property.New("sensu/sensu-slack-handler"),
			"bonsai": property.New(property.NewMap(bonsai))}
		for k, v := range other {
			m[k] = v
		}
		return property.NewMap(m)
	}
	version := func(v string) map[string]property.Value { return map[string]property.Value{"version": property.New(v)} }
	// expect checks the version, the URL of the build and the annotations of the checked inputs
	expect := func(name string, got map[string]any, failures []p.CheckFailure, requests int32, want string,
		wantRequests int32) {
		t.Helper()
		if len(failures) > 0 {
			t.Fatalf("%s: failures %v", name, failures)
		}
		gotVersion := got["bonsai"].(map[string]any)["version"]
		builds, _ := got["builds"].([]any)
		annotations, _ := got["annotations"].(map[string]any)
		if gotVersion != want || len(builds) != 1 || !strings.Contains(builds[0].(map[string]any)["url"].(string), want) ||
			annotations["io.sensu.bonsai.version"] != want {
			t.Errorf("%s: version %v, builds %v, annotations %v, want %s", name, gotVersion, builds, annotations, want)
		}
		if requests != wantRequests {
			t.Errorf("%s: %d requests to Bonsai, want %d", name, requests, wantRequests)
		}
	}
	plainMap := func(m map[string]any) property.Map {
		return presource.FromResourcePropertyValue(presource.NewPropertyValue(m)).AsMap()
	}

	latest, failures, requests := check(property.Map{}, asset(nil, nil))
	expect("latest", latest, failures, requests, "1.6.2", 2)

	pinned, failures, requests := check(property.Map{}, asset(version("1.6.1"), nil))
	expect("pinned", pinned, failures, requests, "1.6.1", 2)
	if _, ok := pinned["builds"].([]any)[0].(map[string]any)["filters"]; ok {
		t.Errorf("pinned: empty filters are set: %v", pinned["builds"])
	}

	got, failures, requests := check(plainMap(latest), asset(version("1.6.2"), nil))
	expect("pinned at the version before", got, failures, requests, "1.6.2", 0)

	got, failures, requests = check(plainMap(latest), asset(nil, nil))
	expect("latest at the version before", got, failures, requests, "1.6.2", 1)

	got, failures, requests = check(plainMap(pinned), asset(nil, nil))
	expect("upgrade", got, failures, requests, "1.6.2", 2)

	got, failures, requests = check(property.Map{}, asset(nil, map[string]property.Value{
		"annotations": property.New(property.NewMap(map[string]property.Value{"team": property.New("ops")}))}))
	expect("annotations", got, failures, requests, "1.6.2", 2)
	if got["annotations"].(map[string]any)["team"] != "ops" {
		t.Errorf("annotations: %v", got["annotations"])
	}

	other := property.NewMap(map[string]property.Value{"name": property.New("slack"),
		"bonsai": property.New(property.NewMap(map[string]property.Value{"asset": property.New("sensu/sensu-slack-handler")}))})
	got, failures, requests = check(property.Map{}, other)
	expect("other name", got, failures, requests, "1.6.2", 2)

	bonsai.down.Store(true)
	got, failures, requests = check(plainMap(latest), asset(nil, nil))
	expect("down, with the version before", got, failures, requests, "1.6.2", 1)

	if _, failures, _ = check(property.Map{}, asset(nil, nil)); len(failures) == 0 {
		t.Error("down, without a version before: no failure")
	}
	bonsai.down.Store(false)

	if _, failures, _ = check(property.Map{}, asset(version("2.0.0"), nil)); len(failures) == 0 ||
		!strings.Contains(failures[0].Reason, "1.6.1, 1.6.2") {
		t.Errorf("missing version: %v", failures)
	}
	builds := property.New(property.NewArray([]property.Value{property.New(property.NewMap(map[string]property.Value{
		"url": property.New("https://example.com/a.tar.gz"), "sha512": property.New("a")}))}))
	if _, failures, _ = check(property.Map{}, asset(nil, map[string]property.Value{"builds": builds})); len(failures) == 0 {
		t.Error("bonsai and builds: no failure")
	}
}

// A refresh gets the asset from Sensu, which does not have bonsai
func TestAssetKeepsBonsai(t *testing.T) {
	old := AssetArgs{Bonsai: &BonsaiAsset{Version: ptr("1.6.2")}}
	var current AssetArgs
	current.keepWriteOnly(&old)
	if current.Bonsai == nil || *current.Bonsai.Version != "1.6.2" {
		t.Errorf("bonsai: %+v", current.Bonsai)
	}
}
