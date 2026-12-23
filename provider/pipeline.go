package provider

import "github.com/pulumi/pulumi-go-provider/infer"

// Pipeline is a Sensu pipeline, the core/v2 Pipeline.
type Pipeline struct {
	base[PipelineArgs, *PipelineArgs]
}

func (p *Pipeline) Annotate(a infer.Annotator) {
	a.Describe(&p, "A pipeline processes the events of the checks that list it in pipelines. Each workflow runs "+
		"filters, a mutator and a handler.\n\nThe ID of a pipeline is namespace/name.")
}

type PipelineArgs struct {
	Metadata
	Workflows       []PipelineWorkflow `pulumi:"workflows" sensu:"workflows"`
	ContinueOnError *bool              `pulumi:"continueOnError,optional" sensu:"continue_on_error"`
}

func (*PipelineArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "Pipeline", plural: "pipelines", namespaced: true}
}

func (p *PipelineArgs) Annotate(a infer.Annotator) {
	a.Describe(&p.Workflows, "The workflows, which Sensu runs for each event.")
	a.Describe(&p.ContinueOnError, "Whether to run the other workflows when one fails.")
}

// PipelineWorkflow runs filters, a mutator and a handler for an event.
type PipelineWorkflow struct {
	Name    string              `pulumi:"name" sensu:"name"`
	Filters []ResourceReference `pulumi:"filters,optional" sensu:"filters"`
	Mutator *ResourceReference  `pulumi:"mutator,optional" sensu:"mutator"`
	Handler ResourceReference   `pulumi:"handler" sensu:"handler"`
}

func (w *PipelineWorkflow) Annotate(a infer.Annotator) {
	a.Describe(&w.Name, "The name of the workflow.")
	a.Describe(&w.Filters, "The filters, with type EventFilter and apiVersion core/v2.")
	a.Describe(&w.Mutator, "The mutator, with type Mutator and apiVersion core/v2.")
	a.Describe(&w.Handler, "The handler: a Handler with apiVersion core/v2, or a TCPStreamHandler or "+
		"SumoLogicMetricsHandler with apiVersion pipeline/v1.")
}

// TcpStreamHandler is a pipeline/v1 TCPStreamHandler.
type TcpStreamHandler struct { //nolint:revive // The name is the schema's token
	base[TcpStreamHandlerArgs, *TcpStreamHandlerArgs]
}

func (h *TcpStreamHandler) Annotate(a infer.Annotator) {
	a.Describe(&h, "A TCP stream handler sends events to a TCP socket, with a pool of persistent connections. "+
		"Pipelines use it as a handler with type TCPStreamHandler and apiVersion pipeline/v1.\n\n"+
		"The ID of a TCP stream handler is namespace/name.")
}

type TcpStreamHandlerArgs struct { //nolint:revive // The name is the schema's token
	Metadata
	Address           string  `pulumi:"address" sensu:"address"`
	MaxConnections    *int    `pulumi:"maxConnections,optional" sensu:"max_connections"`
	MinReconnectDelay *string `pulumi:"minReconnectDelay,optional" sensu:"min_reconnect_delay,computed"`
	MaxReconnectDelay *string `pulumi:"maxReconnectDelay,optional" sensu:"max_reconnect_delay,computed"`
	TLSCACertFile     *string `pulumi:"tlsCaCertFile,optional" sensu:"tls_ca_cert_file"`
	TLSCertFile       *string `pulumi:"tlsCertFile,optional" sensu:"tls_cert_file"`
	TLSKeyFile        *string `pulumi:"tlsKeyFile,optional" sensu:"tls_key_file"`
}

func (*TcpStreamHandlerArgs) kind() kind {
	return kind{apiVersion: "pipeline/v1", typeName: "TCPStreamHandler", plural: "tcp-stream-handlers",
		namespaced: true, wrapped: true}
}

func (h *TcpStreamHandlerArgs) Annotate(a infer.Annotator) {
	a.Describe(&h.Address, "The host and port of the socket, such as 127.0.0.1:4242.")
	a.Describe(&h.MaxConnections, "The most connections that the backend opens.")
	a.Describe(&h.MinReconnectDelay, "The shortest delay before a new connection, as a duration such as 10ms.")
	a.Describe(&h.MaxReconnectDelay, "The longest delay before a new connection, as a duration such as 10s.")
	a.Describe(&h.TLSCACertFile, "The path, on the backend, of a PEM file of certificate authorities to trust.")
	a.Describe(&h.TLSCertFile, "The path, on the backend, of a PEM client certificate.")
	a.Describe(&h.TLSKeyFile, "The path, on the backend, of the client certificate's PEM key.")
}

// SumoLogicMetricsHandler is a pipeline/v1 SumoLogicMetricsHandler.
type SumoLogicMetricsHandler struct {
	base[SumoLogicMetricsHandlerArgs, *SumoLogicMetricsHandlerArgs]
}

func (h *SumoLogicMetricsHandler) Annotate(a infer.Annotator) {
	a.Describe(&h, "A Sumo Logic metrics handler sends metrics to a Sumo Logic HTTP source. Pipelines use it as a "+
		"handler with type SumoLogicMetricsHandler and apiVersion pipeline/v1.\n\n"+
		"The ID of a Sumo Logic metrics handler is namespace/name.")
}

type SumoLogicMetricsHandlerArgs struct {
	Metadata
	URL            string            `pulumi:"url" sensu:"url"`
	Secrets        []SecretReference `pulumi:"secrets,optional" sensu:"secrets"`
	MaxConnections *int              `pulumi:"maxConnections,optional" sensu:"max_connections"`
	Timeout        *string           `pulumi:"timeout,optional" sensu:"timeout,computed"`
}

func (*SumoLogicMetricsHandlerArgs) kind() kind {
	return kind{apiVersion: "pipeline/v1", typeName: "SumoLogicMetricsHandler", plural: "sumo-logic-metrics-handlers",
		namespaced: true, wrapped: true}
}

func (h *SumoLogicMetricsHandlerArgs) Annotate(a infer.Annotator) {
	a.Describe(&h.URL, "The URL of the Sumo Logic HTTP source. It can be a secret, such as $SUMO_LOGIC_URL, from "+
		"secrets.")
	a.Describe(&h.Secrets, "Secrets for url.")
	a.Describe(&h.MaxConnections, "The most connections that the backend opens.")
	a.Describe(&h.Timeout, "How long a request can take, as a duration such as 10s.")
}
