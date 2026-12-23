package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/property"
)

// Metadata is the metadata of a resource that belongs to a namespace.
type Metadata struct {
	Name        string            `pulumi:"name" provider:"replaceOnChanges"`
	Namespace   *string           `pulumi:"namespace,optional" provider:"replaceOnChanges"`
	Labels      map[string]string `pulumi:"labels,optional"`
	Annotations map[string]string `pulumi:"annotations,optional"`
}

func (m *Metadata) Annotate(a infer.Annotator) {
	a.Describe(&m.Name, "The name of the resource. It defaults to the Pulumi resource name with a random suffix. "+
		"Changing it replaces the resource.")
	a.Describe(&m.Namespace, "The namespace of the resource. It defaults to the provider's namespace. "+
		"Changing it replaces the resource.")
	a.Describe(&m.Labels, "Labels for the resource, which Sensu can use in filters and in tokens.")
	a.Describe(&m.Annotations, "Annotations for the resource, which are not used to identify it.")
}

func (m *Metadata) AutoName(autoname infer.SetAutoName) {
	autoname(&m.Name, infer.AutoNameConfig{})
}

func (m *Metadata) wireMetadata() wireMetadata {
	ns := ""
	if m.Namespace != nil {
		ns = *m.Namespace
	}
	return wireMetadata{Name: m.Name, Namespace: ns, Labels: m.Labels, Annotations: m.Annotations}
}

func (m *Metadata) setWireMetadata(w wireMetadata) {
	ns := w.Namespace
	m.Name, m.Namespace, m.Labels, m.Annotations = w.Name, &ns, emptyMapToNil(w.Labels), emptyMapToNil(w.Annotations)
}

func (m *Metadata) namespaceField() **string { return &m.Namespace }

// ClusterMetadata is the metadata of a resource that does not belong to a namespace.
type ClusterMetadata struct {
	Name        string            `pulumi:"name" provider:"replaceOnChanges"`
	Labels      map[string]string `pulumi:"labels,optional"`
	Annotations map[string]string `pulumi:"annotations,optional"`
}

func (m *ClusterMetadata) Annotate(a infer.Annotator) {
	a.Describe(&m.Name, "The name of the resource. It defaults to the Pulumi resource name with a random suffix. "+
		"Changing it replaces the resource.")
	a.Describe(&m.Labels, "Labels for the resource.")
	a.Describe(&m.Annotations, "Annotations for the resource, which are not used to identify it.")
}

func (m *ClusterMetadata) AutoName(autoname infer.SetAutoName) {
	autoname(&m.Name, infer.AutoNameConfig{})
}

func (m *ClusterMetadata) wireMetadata() wireMetadata {
	return wireMetadata{Name: m.Name, Labels: m.Labels, Annotations: m.Annotations}
}

func (m *ClusterMetadata) setWireMetadata(w wireMetadata) {
	m.Name, m.Labels, m.Annotations = w.Name, emptyMapToNil(w.Labels), emptyMapToNil(w.Annotations)
}

func (m *ClusterMetadata) namespaceField() **string { return nil }

// args is implemented by the inputs of each resource that base manages. The metadata structs implement all of it but
// kind.
type args interface {
	kind() kind
	// wireMetadata returns the metadata for the Sensu API.
	wireMetadata() wireMetadata
	// setWireMetadata sets the metadata from the Sensu API.
	setWireMetadata(wireMetadata)
	// namespaceField returns the namespace input, or nil for a resource that does not belong to a namespace.
	namespaceField() **string
}

func emptyMapToNil(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return m
}

func emptySliceToNil(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s
}

// base implements the Pulumi resource lifecycle for a Sensu resource whose inputs, A, are also its state. A embeds
// Metadata or ClusterMetadata, and its other fields have json tags with their names in the Sensu API.
type base[A any, PA interface {
	*A
	args
}] struct{}

// Check applies the defaults, including the provider's namespace.
func (base[A, PA]) Check(ctx context.Context, req infer.CheckRequest) (infer.CheckResponse[A], error) {
	inputs, failures, err := infer.DefaultCheck[A](ctx, req.NewInputs)
	if err != nil || len(failures) > 0 {
		return infer.CheckResponse[A]{Inputs: inputs, Failures: failures}, err
	}
	if ns := PA(&inputs).namespaceField(); ns != nil {
		defaultNamespace(ctx, req.NewInputs, ns)
	}
	return infer.CheckResponse[A]{Inputs: inputs}, nil
}

// defaultNamespace sets the namespace to the provider's namespace, if the inputs do not have one. It does not change
// a namespace that is not known yet.
func defaultNamespace(ctx context.Context, inputs property.Map, namespace **string) {
	if v, ok := inputs.GetOk("namespace"); ok && !v.IsNull() {
		return
	}
	ns := infer.GetConfig[Config](ctx).namespace()
	*namespace = &ns
}

func (base[A, PA]) Create(ctx context.Context, req infer.CreateRequest[A]) (infer.CreateResponse[A], error) {
	inputs := req.Inputs
	a := PA(&inputs)
	k, meta := a.kind(), a.wireMetadata()
	id := k.id(meta.Namespace, meta.Name)
	if req.DryRun {
		return infer.CreateResponse[A]{ID: id, Output: inputs}, nil
	}
	c := infer.GetConfig[Config](ctx).client
	if _, err := c.do(ctx, http.MethodPost, k.collectionPath(meta.Namespace), k.encode(meta, a)); err != nil {
		if isConflict(err) {
			return infer.CreateResponse[A]{}, alreadyExists(k, id)
		}
		return infer.CreateResponse[A]{}, err
	}
	return infer.CreateResponse[A]{ID: id, Output: inputs}, nil
}

// alreadyExists explains how to manage a resource that exists already.
func alreadyExists(k kind, id string) error {
	return fmt.Errorf("the %s %q already exists in Sensu. To manage it with Pulumi, import it with its ID %q",
		k.typeName, id, id)
}

func (base[A, PA]) Update(ctx context.Context, req infer.UpdateRequest[A, A]) (infer.UpdateResponse[A], error) {
	inputs := req.Inputs
	if req.DryRun {
		return infer.UpdateResponse[A]{Output: inputs}, nil
	}
	a := PA(&inputs)
	k, meta := a.kind(), a.wireMetadata()
	c := infer.GetConfig[Config](ctx).client
	if _, err := c.do(ctx, http.MethodPut, k.itemPath(meta.Namespace, meta.Name), k.encode(meta, a)); err != nil {
		return infer.UpdateResponse[A]{}, err
	}
	return infer.UpdateResponse[A]{Output: inputs}, nil
}

// Read gets the resource from Sensu, for a refresh or an import. A resource that Sensu does not have is returned
// with an empty ID, so that Pulumi removes it from the state.
func (base[A, PA]) Read(ctx context.Context, req infer.ReadRequest[A, A]) (infer.ReadResponse[A, A], error) {
	var zero A
	k := PA(&zero).kind()
	ns, name, err := k.parseID(req.ID)
	if err != nil {
		return infer.ReadResponse[A, A]{}, err
	}
	c := infer.GetConfig[Config](ctx).client
	resp, err := c.do(ctx, http.MethodGet, k.itemPath(ns, name), nil)
	if isNotFound(err) {
		return infer.ReadResponse[A, A]{}, nil
	}
	if err != nil {
		return infer.ReadResponse[A, A]{}, err
	}
	var current A
	a := PA(&current)
	meta, err := k.decode(resp.body, a)
	if err != nil {
		return infer.ReadResponse[A, A]{}, fmt.Errorf("decoding the %s %q: %w", k.typeName, req.ID, err)
	}
	a.setWireMetadata(meta)
	normalize(&current, &req.Inputs)
	if r, ok := any(a).(interface{ keepWriteOnly(old any) }); ok {
		r.keepWriteOnly(&req.Inputs)
	}
	return infer.ReadResponse[A, A]{ID: k.id(ns, meta.Name), Inputs: current, State: current}, nil
}

func (base[A, PA]) Delete(ctx context.Context, req infer.DeleteRequest[A]) (infer.DeleteResponse, error) {
	state := req.State
	a := PA(&state)
	meta := a.wireMetadata()
	c := infer.GetConfig[Config](ctx).client
	return infer.DeleteResponse{}, c.deleteIgnoringNotFound(ctx, a.kind().itemPath(meta.Namespace, meta.Name))
}

// Make sure that base implements the optional parts of the lifecycle.
var (
	_ infer.CustomCheck[CheckArgs]             = base[CheckArgs, *CheckArgs]{}
	_ infer.CustomCheck[AssetArgs]             = Asset{}
	_ infer.CustomUpdate[CheckArgs, CheckArgs] = base[CheckArgs, *CheckArgs]{}
	_ infer.CustomRead[CheckArgs, CheckArgs]   = base[CheckArgs, *CheckArgs]{}
	_ infer.CustomDelete[CheckArgs]            = base[CheckArgs, *CheckArgs]{}
)
