package provider

import (
	"context"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
)

// Handler is a Sensu event handler, the core/v2 Handler.
type Handler struct {
	base[HandlerArgs, *HandlerArgs]
}

func (h *Handler) Annotate(a infer.Annotator) {
	a.Describe(&h, "A handler processes events: a pipe handler runs a command with the event on its standard input, "+
		"a TCP or UDP handler sends the event to a socket, and a set handler runs other handlers.\n\n"+
		"The ID of a handler is namespace/name.")
}

type HandlerArgs struct {
	Metadata
	Type          *string           `pulumi:"type,optional" sensu:"type"`
	Command       *string           `pulumi:"command,optional" sensu:"command"`
	Timeout       *int              `pulumi:"timeout,optional" sensu:"timeout"`
	Socket        *HandlerSocket    `pulumi:"socket,optional" sensu:"socket"`
	Handlers      []string          `pulumi:"handlers,optional" sensu:"handlers"`
	Filters       []string          `pulumi:"filters,optional" sensu:"filters"`
	Mutator       *string           `pulumi:"mutator,optional" sensu:"mutator"`
	EnvVars       []string          `pulumi:"envVars,optional" sensu:"env_vars"`
	RuntimeAssets []string          `pulumi:"runtimeAssets,optional" sensu:"runtime_assets"`
	Secrets       []SecretReference `pulumi:"secrets,optional" sensu:"secrets"`
}

func (*HandlerArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "Handler", plural: "handlers", namespaced: true}
}

func (h *HandlerArgs) Annotate(a infer.Annotator) {
	a.Describe(&h.Type, "The type of handler: pipe, tcp, udp or set.")
	a.SetDefault(&h.Type, "pipe")
	a.Describe(&h.Command, "The command that a pipe handler runs.")
	a.Describe(&h.Timeout, "How long, in seconds, the command or the connection can take.")
	a.Describe(&h.Socket, "The address of a tcp or udp handler.")
	a.Describe(&h.Handlers, "The handlers that a set handler runs.")
	a.Describe(&h.Filters, "The filters that an event must pass before the handler runs.")
	a.Describe(&h.Mutator, "The mutator that changes the event before the handler runs.")
	a.Describe(&h.EnvVars, "Environment variables for the command, such as \"SLACK_CHANNEL=#alerts\".")
	a.Describe(&h.RuntimeAssets, "The names of the assets that the command needs.")
	a.Describe(&h.Secrets, "Environment variables for the command from Sensu secrets.")
}

// HandlerSocket is the address of a TCP or UDP handler.
type HandlerSocket struct {
	Host string `pulumi:"host" sensu:"host"`
	Port int    `pulumi:"port" sensu:"port"`
}

func (s *HandlerSocket) Annotate(a infer.Annotator) {
	a.Describe(&s.Host, "The host name or address.")
	a.Describe(&s.Port, "The port.")
}

// EventFilter is a Sensu event filter, the core/v2 EventFilter.
type EventFilter struct {
	base[EventFilterArgs, *EventFilterArgs]
}

func (f *EventFilter) Annotate(a infer.Annotator) {
	a.Describe(&f, "An event filter allows or denies events before a handler runs, with JavaScript expressions.\n\n"+
		"The ID of an event filter is namespace/name.")
}

type EventFilterArgs struct {
	Metadata
	Action        string          `pulumi:"action" sensu:"action"`
	Expressions   []string        `pulumi:"expressions" sensu:"expressions"`
	When          *TimeWindowWhen `pulumi:"when,optional" sensu:"when"`
	RuntimeAssets []string        `pulumi:"runtimeAssets,optional" sensu:"runtime_assets"`
}

func (*EventFilterArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "EventFilter", plural: "filters", namespaced: true}
}

func (f *EventFilterArgs) Annotate(a infer.Annotator) {
	a.Describe(&f.Action, "allow, to pass the events that match all the expressions, or deny, to stop them.")
	a.Describe(&f.Expressions, "JavaScript expressions, such as \"event.check.occurrences == 1\". An event "+
		"matches if all of them are true.")
	a.Describe(&f.When, "Time windows in which the filter applies.")
	a.Describe(&f.RuntimeAssets, "The names of assets with JavaScript libraries for the expressions.")
}

// Mutator is a Sensu mutator, the core/v2 Mutator.
type Mutator struct {
	base[MutatorArgs, *MutatorArgs]
}

func (m *Mutator) Annotate(a infer.Annotator) {
	a.Describe(&m, "A mutator changes an event before a handler runs, with a command or with JavaScript.\n\n"+
		"The ID of a mutator is namespace/name.")
}

type MutatorArgs struct {
	Metadata
	Type          *string           `pulumi:"type,optional" sensu:"type"`
	Command       *string           `pulumi:"command,optional" sensu:"command"`
	Eval          *string           `pulumi:"eval,optional" sensu:"eval"`
	Timeout       *int              `pulumi:"timeout,optional" sensu:"timeout"`
	EnvVars       []string          `pulumi:"envVars,optional" sensu:"env_vars"`
	RuntimeAssets []string          `pulumi:"runtimeAssets,optional" sensu:"runtime_assets"`
	Secrets       []SecretReference `pulumi:"secrets,optional" sensu:"secrets"`
}

func (*MutatorArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "Mutator", plural: "mutators", namespaced: true}
}

func (m *MutatorArgs) Annotate(a infer.Annotator) {
	a.Describe(&m.Type, "pipe, to run command with the event on its standard input, or javascript, to run eval. "+
		"Sensu uses pipe if it is not set.")
	a.Describe(&m.Command, "The command of a pipe mutator.")
	a.Describe(&m.Eval, "The ECMAScript 5 expression of a javascript mutator.")
	a.Describe(&m.Timeout, "How long, in seconds, the mutator can run.")
	a.Describe(&m.EnvVars, "Environment variables for the mutator.")
	a.Describe(&m.RuntimeAssets, "The names of the assets that the mutator needs.")
	a.Describe(&m.Secrets, "Environment variables for the mutator from Sensu secrets.")
}

// Hook is a Sensu check hook, the core/v2 HookConfig.
type Hook struct {
	base[HookArgs, *HookArgs]
}

func (h *Hook) Annotate(a infer.Annotator) {
	a.Describe(&h, "A hook runs a command on the agent after a check, depending on the check's result, and adds "+
		"its output to the event. Checks list their hooks in checkHooks.\n\n"+
		"The ID of a hook is namespace/name.")
}

type HookArgs struct {
	Metadata
	Command       string   `pulumi:"command" sensu:"command"`
	Timeout       *int     `pulumi:"timeout,optional" sensu:"timeout"`
	Stdin         *bool    `pulumi:"stdin,optional" sensu:"stdin"`
	RuntimeAssets []string `pulumi:"runtimeAssets,optional" sensu:"runtime_assets"`
}

func (*HookArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "HookConfig", plural: "hooks", namespaced: true}
}

func (h *HookArgs) Annotate(a infer.Annotator) {
	a.Describe(&h.Command, "The command that the agent runs.")
	a.Describe(&h.Timeout, "How long, in seconds, the command can run. It must be more than 0.")
	a.SetDefault(&h.Timeout, 60)
	a.Describe(&h.Stdin, "Whether the agent writes the event, as JSON, to the command's standard input.")
	a.Describe(&h.RuntimeAssets, "The names of the assets that the command needs.")
}

// Asset is a Sensu dynamic runtime asset, the core/v2 Asset.
type Asset struct {
	base[AssetArgs, *AssetArgs]
}

func (s *Asset) Annotate(a infer.Annotator) {
	a.Describe(&s, "An asset is an archive of executables or libraries that agents and backends download and "+
		"install to run checks, handlers, mutators and filters. Set bonsai to get the archives from Bonsai.\n\n"+
		"The ID of an asset is namespace/name.")
}

// Check applies the defaults and, for an asset that sets bonsai, gets its archives and annotations from Bonsai. It
// does not use Bonsai while the inputs that it needs are not known.
func (s Asset) Check(ctx context.Context, req infer.CheckRequest) (infer.CheckResponse[AssetArgs], error) {
	resp, err := s.base.Check(ctx, req)
	if err != nil || len(resp.Failures) > 0 || resp.Inputs.Bonsai == nil ||
		req.NewInputs.Get("bonsai").HasComputed() || req.NewInputs.Get("name").HasComputed() {
		return resp, err
	}
	if resp.Inputs.hasArchives() {
		resp.Failures = []p.CheckFailure{{Property: "bonsai",
			Reason: "set bonsai, or url and sha512, or builds, but not more than one of them"}}
		return resp, nil
	}
	var old *AssetArgs
	if req.OldInputs.Len() > 0 {
		if inputs, failures, err := infer.DefaultCheck[AssetArgs](ctx, req.OldInputs); err == nil && len(failures) == 0 {
			old = &inputs
		}
	}
	if err := fillFromBonsai(ctx, &resp.Inputs, old); err != nil {
		resp.Failures = []p.CheckFailure{{Property: "bonsai", Reason: err.Error()}}
	}
	return resp, nil
}

type AssetArgs struct {
	Metadata
	URL     *string           `pulumi:"url,optional" sensu:"url"`
	Sha512  *string           `pulumi:"sha512,optional" sensu:"sha512"`
	Filters []string          `pulumi:"filters,optional" sensu:"filters"`
	Headers map[string]string `pulumi:"headers,optional" sensu:"headers"`
	Builds  []AssetBuild      `pulumi:"builds,optional" sensu:"builds"`
	Bonsai  *BonsaiAsset      `pulumi:"bonsai,optional"`
}

func (*AssetArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "Asset", plural: "assets", namespaced: true}
}

// keepWriteOnly keeps bonsai from the inputs before a refresh, as Sensu does not have it.
func (s *AssetArgs) keepWriteOnly(old any) {
	if o, ok := old.(*AssetArgs); ok {
		s.Bonsai = o.Bonsai
	}
}

func (s *AssetArgs) Annotate(a infer.Annotator) {
	a.Describe(&s.Bonsai, "The asset in Bonsai, the registry of Sensu assets, that the archives and the "+
		"io.sensu.bonsai annotations come from, as with sensuctl asset add. Do not set url, sha512, filters, headers "+
		"or builds with it.")
	a.Describe(&s.URL, "The URL of the archive. Set url and sha512, or builds, or bonsai.")
	a.Describe(&s.Sha512, "The SHA-512 checksum of the archive.")
	a.Describe(&s.Filters, "Sensu query expressions that an agent must match to install the asset, such as "+
		"\"entity.system.os == 'linux'\".")
	a.Describe(&s.Headers, "HTTP headers for the download.")
	a.Describe(&s.Builds, "Archives for different platforms. An agent installs the first one whose filters match.")
}

// AssetBuild is an archive of an asset for one platform.
type AssetBuild struct {
	URL     string            `pulumi:"url" sensu:"url"`
	Sha512  string            `pulumi:"sha512" sensu:"sha512"`
	Filters []string          `pulumi:"filters,optional" sensu:"filters"`
	Headers map[string]string `pulumi:"headers,optional" sensu:"headers"`
}

func (b *AssetBuild) Annotate(a infer.Annotator) {
	a.Describe(&b.URL, "The URL of the archive.")
	a.Describe(&b.Sha512, "The SHA-512 checksum of the archive.")
	a.Describe(&b.Filters, "Sensu query expressions that an agent must match to install this build.")
	a.Describe(&b.Headers, "HTTP headers for the download.")
}

// Entity is a Sensu entity, the core/v2 Entity.
type Entity struct {
	base[EntityArgs, *EntityArgs]
}

func (e *Entity) Annotate(a infer.Annotator) {
	a.Describe(&e, "An entity is something that Sensu monitors. Use this resource for proxy entities, which "+
		"represent things that do not run an agent, such as a website or a network switch. Agents create and "+
		"update their own entities, so do not manage an agent's entity with Pulumi.\n\n"+
		"The ID of an entity is namespace/name.")
}

type EntityArgs struct {
	Metadata
	EntityClass       *string         `pulumi:"entityClass,optional" sensu:"entity_class"`
	Subscriptions     []string        `pulumi:"subscriptions,optional" sensu:"subscriptions"`
	Deregister        *bool           `pulumi:"deregister,optional" sensu:"deregister"`
	Deregistration    *Deregistration `pulumi:"deregistration,optional" sensu:"deregistration"`
	KeepaliveHandlers []string        `pulumi:"keepaliveHandlers,optional" sensu:"keepalive_handlers"`
	Redact            []string        `pulumi:"redact,optional" sensu:"redact"`
}

func (*EntityArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "Entity", plural: "entities", namespaced: true}
}

func (e *EntityArgs) Annotate(a infer.Annotator) {
	a.Describe(&e.EntityClass, "The class of the entity, usually proxy. Sensu uses proxy if it is not set.")
	a.SetDefault(&e.EntityClass, "proxy")
	a.Describe(&e.Subscriptions, "The subscriptions of the entity. Checks with one of them run for it.")
	a.Describe(&e.Deregister, "Whether Sensu deletes the entity when its keepalive expires.")
	a.Describe(&e.Deregistration, "The handler of the deregistration event.")
	a.Describe(&e.KeepaliveHandlers, "The handlers of the entity's keepalive events.")
	a.Describe(&e.Redact, "Fields whose values Sensu replaces with REDACTED, such as password.")
}

// Deregistration is the handler of an entity's deregistration event.
type Deregistration struct {
	Handler *string `pulumi:"handler,optional" sensu:"handler"`
}

func (d *Deregistration) Annotate(a infer.Annotator) {
	a.Describe(&d.Handler, "The name of the handler.")
}
