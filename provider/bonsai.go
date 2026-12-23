package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	goversion "github.com/hashicorp/go-version"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
)

// BonsaiAsset is an asset in Bonsai, the registry of Sensu assets, from which an Asset gets its archives.
type BonsaiAsset struct {
	Asset   *string `pulumi:"asset,optional"`
	Version *string `pulumi:"version,optional"`
}

func (b *BonsaiAsset) Annotate(a infer.Annotator) {
	a.Describe(&b.Asset, "The name of the asset in Bonsai, such as sensu/sensu-slack-handler. It defaults to the name "+
		"of the Asset.")
	a.Describe(&b.Version, "The version of the asset, such as 1.6.2. When it is not set, the asset has the latest "+
		"version in Bonsai, as with sensuctl asset add, and a preview shows a new version as a change.")
}

// bonsaiAnnotationPrefix starts the annotations that Bonsai adds to the definition of an asset
const bonsaiAnnotationPrefix = "io.sensu.bonsai."

// bonsaiURL is the URL of the assets in the Bonsai API
var bonsaiURL = "https://bonsai.sensu.io/api/v1/assets"

var bonsaiClient = &http.Client{Timeout: 30 * time.Second}

// getBonsai gets the JSON at path, under bonsaiURL, into out.
func getBonsai(ctx context.Context, path string, out any) error {
	u := bonsaiURL + "/" + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "pulumi-resource-sensu/"+Version)
	resp, err := bonsaiClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Bonsai returned %s for %s", resp.Status, u)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// bonsaiVersions gets the versions of an asset, in the order of the Bonsai API, which is not the order of the versions.
func bonsaiVersions(ctx context.Context, namespace, name string) ([]string, error) {
	var asset struct {
		Versions []struct {
			Version string `json:"version"`
		} `json:"versions"`
	}
	if err := getBonsai(ctx, url.PathEscape(namespace)+"/"+url.PathEscape(name), &asset); err != nil {
		return nil, fmt.Errorf("getting the versions of the Bonsai asset %s/%s: %w", namespace, name, err)
	}
	versions := make([]string, len(asset.Versions))
	for i, v := range asset.Versions {
		versions[i] = v.Version
	}
	return versions, nil
}

// bonsaiRelease gets the definition of one version of an asset, with the version as Bonsai writes it, such as v0.2.2.
// It returns the definition as the inputs of an Asset that has only the archives and the annotations. Empty filters
// and headers are not set, as Sensu does not keep them.
func bonsaiRelease(ctx context.Context, namespace, name, version string) (AssetArgs, error) {
	var release struct {
		Metadata struct {
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
		Spec json.RawMessage `json:"spec"`
	}
	path := url.PathEscape(namespace) + "/" + url.PathEscape(name) + "/" + url.PathEscape(version) + "/release_asset_builds"
	if err := getBonsai(ctx, path, &release); err != nil {
		return AssetArgs{}, fmt.Errorf("getting version %s of the Bonsai asset %s/%s: %w", version, namespace, name, err)
	}
	var definition AssetArgs
	if err := fromWire(release.Spec, &definition); err != nil {
		return AssetArgs{}, fmt.Errorf("decoding version %s of the Bonsai asset %s/%s: %w", version, namespace, name, err)
	}
	definition.Annotations = release.Metadata.Annotations
	definition.Filters, definition.Headers = emptySliceToNil(definition.Filters), emptyMapToNil(definition.Headers)
	for i := range definition.Builds {
		b := &definition.Builds[i]
		b.Filters, b.Headers = emptySliceToNil(b.Filters), emptyMapToNil(b.Headers)
	}
	return definition, nil
}

// parseVersions parses versions as sensuctl does, with github.com/hashicorp/go-version, and leaves out the versions
// that it cannot parse.
func parseVersions(versions []string) []*goversion.Version {
	var parsed []*goversion.Version
	for _, v := range versions {
		if version, err := goversion.NewVersion(v); err == nil {
			parsed = append(parsed, version)
		}
	}
	sort.Sort(goversion.Collection(parsed))
	return parsed
}

// latestVersion returns the highest of versions, as sensuctl asset add does when it is not given a version. It can be
// a prerelease. Returns false when none of versions can be parsed.
func latestVersion(versions []string) (string, bool) {
	parsed := parseVersions(versions)
	if len(parsed) == 0 {
		return "", false
	}
	return parsed[len(parsed)-1].Original(), true
}

// findVersion returns the one of versions that is equal to version, as Bonsai writes it, such as v0.2.2 for 0.2.2.
func findVersion(versions []string, version string) (string, error) {
	want, err := goversion.NewVersion(version)
	if err != nil {
		return "", fmt.Errorf("%q is not a version: %w", version, err)
	}
	parsed := parseVersions(versions)
	for _, v := range parsed {
		if v.Equal(want) {
			return v.Original(), nil
		}
	}
	available := make([]string, len(parsed))
	for i, v := range parsed {
		available[i] = v.Original()
	}
	return "", fmt.Errorf("version %s is not in Bonsai. The versions are %s", version, strings.Join(available, ", "))
}

// bonsaiAssetName returns the name of the asset in Bonsai: bonsai.asset, or else the name of the Asset.
func (s *AssetArgs) bonsaiAssetName() string {
	if s.Bonsai.Asset != nil {
		return *s.Bonsai.Asset
	}
	return s.Name
}

// hasArchives returns true when the inputs set an archive: url, sha512, filters, headers or builds.
func (s *AssetArgs) hasArchives() bool {
	return s.URL != nil || s.Sha512 != nil || len(s.Filters) > 0 || len(s.Headers) > 0 || len(s.Builds) > 0
}

// setArchives sets the archives, and the annotations that start with bonsaiAnnotationPrefix, from definition. The
// other annotations of the inputs stay.
func (s *AssetArgs) setArchives(definition *AssetArgs) {
	s.URL, s.Sha512, s.Filters, s.Headers, s.Builds =
		definition.URL, definition.Sha512, definition.Filters, definition.Headers, definition.Builds
	annotations := map[string]string{}
	for k, v := range definition.Annotations {
		if strings.HasPrefix(k, bonsaiAnnotationPrefix) {
			annotations[k] = v
		}
	}
	for k, v := range s.Annotations {
		annotations[k] = v
	}
	s.Annotations = emptyMapToNil(annotations)
}

// fillFromBonsai sets the archives and the Bonsai annotations of an asset from Bonsai, for bonsai.version or, when it
// is not set, for the latest version, which it then sets as bonsai.version. old is the checked inputs of the asset
// before, or nil. When old has the same Bonsai asset at the version that the asset needs, fillFromBonsai copies its
// archives, so that only a new version needs Bonsai. When Bonsai cannot give the latest version, the asset stays at the
// version of old, with a warning.
func fillFromBonsai(ctx context.Context, inputs *AssetArgs, old *AssetArgs) error {
	asset := inputs.bonsaiAssetName()
	namespace, name, ok := strings.Cut(asset, "/")
	if !ok || namespace == "" || name == "" || strings.Contains(name, "/") {
		return fmt.Errorf("the Bonsai asset %q must be a namespace and a name, such as sensu/sensu-slack-handler", asset)
	}
	if old != nil && (old.Bonsai == nil || old.Bonsai.Version == nil || !old.hasArchives() || old.bonsaiAssetName() != asset) {
		old = nil
	}
	bonsai := *inputs.Bonsai
	inputs.Bonsai = &bonsai

	if bonsai.Version != nil && old != nil && *bonsai.Version == *old.Bonsai.Version {
		inputs.setArchives(old)
		return nil
	}
	versions, err := bonsaiVersions(ctx, namespace, name)
	if err != nil {
		if bonsai.Version == nil && old != nil {
			p.GetLogger(ctx).Warningf("The Bonsai asset %s stays at version %s, as its latest version is not known: %v",
				asset, *old.Bonsai.Version, err)
			bonsai.Version = old.Bonsai.Version
			inputs.setArchives(old)
			return nil
		}
		return err
	}

	var version string
	if bonsai.Version == nil {
		if version, ok = latestVersion(versions); !ok {
			return fmt.Errorf("the Bonsai asset %s does not have a version", asset)
		}
		bonsai.Version = &version
		if old != nil && *old.Bonsai.Version == version {
			inputs.setArchives(old)
			return nil
		}
	} else if version, err = findVersion(versions, *bonsai.Version); err != nil {
		return fmt.Errorf("the Bonsai asset %s: %w", asset, err)
	}
	definition, err := bonsaiRelease(ctx, namespace, name, version)
	if err != nil {
		return err
	}
	inputs.setArchives(&definition)
	return nil
}
