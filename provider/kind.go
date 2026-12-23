package provider

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// kind describes how the Sensu API stores one type of resource.
type kind struct {
	// apiVersion is the API group and version, such as core/v2.
	apiVersion string
	// typeName is the name of the type in the API, such as CheckConfig.
	typeName string
	// plural is the last segment of the collection's path, such as checks.
	plural string
	// namespaced is true if the resource belongs to a namespace.
	namespaced bool
	// wrapped is true for the API groups after core/v2. They are under /api/enterprise, and their body has the
	// resource's fields in spec, next to type, api_version and metadata.
	wrapped bool
}

func (k kind) collectionPath(namespace string) string {
	prefix := "/api/"
	if k.wrapped {
		prefix = "/api/enterprise/"
	}
	if k.namespaced {
		return prefix + k.apiVersion + "/namespaces/" + url.PathEscape(namespace) + "/" + k.plural
	}
	return prefix + k.apiVersion + "/" + k.plural
}

func (k kind) itemPath(namespace, name string) string {
	return k.collectionPath(namespace) + "/" + url.PathEscape(name)
}

// id is the Pulumi ID of a resource: namespace/name, or the name of a resource that does not belong to a namespace.
func (k kind) id(namespace, name string) string {
	if k.namespaced {
		return namespace + "/" + name
	}
	return name
}

// parseID splits an ID into the namespace and the name.
func (k kind) parseID(id string) (namespace, name string, err error) {
	if !k.namespaced {
		if strings.Contains(id, "/") {
			return "", "", fmt.Errorf("the ID of a %s is its name, without a namespace: %q", k.typeName, id)
		}
		return "", id, nil
	}
	namespace, name, ok := strings.Cut(id, "/")
	if !ok || namespace == "" || name == "" {
		return "", "", fmt.Errorf("the ID of a %s is namespace/name: %q", k.typeName, id)
	}
	return namespace, name, nil
}

// wireMetadata is the metadata of a resource in the Sensu API.
type wireMetadata struct {
	Name        string            `json:"name,omitempty"`
	Namespace   string            `json:"namespace,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

// encode returns the body of a request to create or update a resource, from its metadata and from spec, a struct
// with sensu tags for the other fields.
func (k kind) encode(meta wireMetadata, spec any) any {
	fields, ok := toWire(spec).(map[string]any)
	if !ok {
		fields = map[string]any{}
	}
	if k.wrapped {
		return struct {
			Type       string         `json:"type"`
			APIVersion string         `json:"api_version"`
			Metadata   wireMetadata   `json:"metadata"`
			Spec       map[string]any `json:"spec"`
		}{k.typeName, k.apiVersion, meta, fields}
	}
	fields["metadata"] = meta
	return fields
}

// decode reads a resource from the Sensu API into its metadata and spec.
func (k kind) decode(data []byte, spec any) (wireMetadata, error) {
	var envelope struct {
		Metadata wireMetadata    `json:"metadata"`
		Spec     json.RawMessage `json:"spec"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return wireMetadata{}, err
	}
	if k.wrapped {
		data = envelope.Spec
	}
	if err := fromWire(data, spec); err != nil {
		return wireMetadata{}, err
	}
	return envelope.Metadata, nil
}
