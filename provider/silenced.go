package provider

import "github.com/pulumi/pulumi-go-provider/infer"

// Silenced is a Sensu silence, the core/v2 Silenced.
type Silenced struct {
	base[SilencedArgs, *SilencedArgs]
}

func (s *Silenced) Annotate(a infer.Annotator) {
	a.Describe(&s, "A silence stops the handlers of the events of a check, of a subscription, or of a check on a "+
		"subscription. Sensu names it subscription:check, with * for the part that it does not set, such as "+
		"linux:* or *:check-cpu.\n\n"+
		"The ID of a silence is namespace/name, such as default/linux:check-cpu.")
}

type SilencedArgs struct {
	NamespaceMetadata
	Subscription    *string `pulumi:"subscription,optional" provider:"replaceOnChanges" sensu:"subscription"`
	Check           *string `pulumi:"check,optional" provider:"replaceOnChanges" sensu:"check"`
	Begin           *int    `pulumi:"begin,optional" sensu:"begin,computed"`
	Expire          *int    `pulumi:"expire,optional" sensu:"expire,computed"`
	ExpireOnResolve *bool   `pulumi:"expireOnResolve,optional" sensu:"expire_on_resolve"`
	Reason          *string `pulumi:"reason,optional" sensu:"reason"`
}

func (*SilencedArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "Silenced", plural: "silenced", namespaced: true}
}

func (s *SilencedArgs) Annotate(a infer.Annotator) {
	a.Describe(&s.Subscription, "The subscription to silence, such as linux, or entity:name for one entity. Set "+
		"subscription, check or both. Changing it replaces the silence.")
	a.Describe(&s.Check, "The name of the check to silence. Changing it replaces the silence.")
	a.Describe(&s.Begin, "When the silence begins, in seconds since the Unix epoch. It begins now if it is not set.")
	a.Describe(&s.Expire, "How long, in seconds, the silence lasts. It lasts until it is deleted if it is not set, "+
		"or if it is -1.")
	a.Describe(&s.ExpireOnResolve, "Whether the silence ends when the check's status returns to OK.")
	a.Describe(&s.Reason, "Why the events are silenced.")
}

// wireMetadata adds the name that Sensu gives the silence.
func (s *SilencedArgs) wireMetadata() wireMetadata {
	w := s.NamespaceMetadata.wireMetadata()
	part := func(v *string) string {
		if v == nil || *v == "" {
			return "*"
		}
		return *v
	}
	w.Name = part(s.Subscription) + ":" + part(s.Check)
	return w
}

// NamespaceMetadata is the metadata of a resource that belongs to a namespace, and whose name Sensu sets.
type NamespaceMetadata struct {
	Namespace   *string           `pulumi:"namespace,optional" provider:"replaceOnChanges"`
	Labels      map[string]string `pulumi:"labels,optional"`
	Annotations map[string]string `pulumi:"annotations,optional"`
}

func (m *NamespaceMetadata) Annotate(a infer.Annotator) {
	a.Describe(&m.Namespace, "The namespace of the resource. It defaults to the provider's namespace. "+
		"Changing it replaces the resource.")
	a.Describe(&m.Labels, "Labels for the resource.")
	a.Describe(&m.Annotations, "Annotations for the resource, which are not used to identify it.")
}

func (m *NamespaceMetadata) wireMetadata() wireMetadata {
	ns := ""
	if m.Namespace != nil {
		ns = *m.Namespace
	}
	return wireMetadata{Namespace: ns, Labels: m.Labels, Annotations: m.Annotations}
}

func (m *NamespaceMetadata) setWireMetadata(w wireMetadata) {
	ns := w.Namespace
	m.Namespace, m.Labels, m.Annotations = &ns, emptyMapToNil(w.Labels), emptyMapToNil(w.Annotations)
}

func (m *NamespaceMetadata) namespaceField() **string { return &m.Namespace }
