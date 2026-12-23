package provider

import (
	"encoding/json"
	"fmt"

	"github.com/pulumi/pulumi-go-provider/infer"
)

// Check is a Sensu check, the core/v2 CheckConfig.
type Check struct {
	base[CheckArgs, *CheckArgs]
}

func (c *Check) Annotate(a infer.Annotator) {
	a.Describe(&c, "A check runs a command on the agents that have one of its subscriptions, at an interval or on a "+
		"cron schedule, and creates an event from the result.\n\n"+
		"The ID of a check is namespace/name, such as default/check-cpu.")
}

type CheckArgs struct {
	Metadata
	Command                string               `pulumi:"command" sensu:"command"`
	Subscriptions          []string             `pulumi:"subscriptions,optional" sensu:"subscriptions"`
	Interval               *int                 `pulumi:"interval,optional" sensu:"interval"`
	Cron                   *string              `pulumi:"cron,optional" sensu:"cron"`
	Publish                *bool                `pulumi:"publish,optional" sensu:"publish"`
	Handlers               []string             `pulumi:"handlers,optional" sensu:"handlers"`
	Pipelines              []ResourceReference  `pulumi:"pipelines,optional" sensu:"pipelines"`
	FallbackPipeline       *ResourceReference   `pulumi:"fallbackPipeline,optional" sensu:"fallback_pipeline"`
	Timeout                *int                 `pulumi:"timeout,optional" sensu:"timeout"`
	TTL                    *int                 `pulumi:"ttl,optional" sensu:"ttl"`
	TTLStatus              *int                 `pulumi:"ttlStatus,optional" sensu:"ttl_status"`
	Stdin                  *bool                `pulumi:"stdin,optional" sensu:"stdin"`
	LowFlapThreshold       *int                 `pulumi:"lowFlapThreshold,optional" sensu:"low_flap_threshold"`
	HighFlapThreshold      *int                 `pulumi:"highFlapThreshold,optional" sensu:"high_flap_threshold"`
	RuntimeAssets          []string             `pulumi:"runtimeAssets,optional" sensu:"runtime_assets"`
	CheckHooks             []CheckHook          `pulumi:"checkHooks,optional" sensu:"check_hooks"`
	ProxyEntityName        *string              `pulumi:"proxyEntityName,optional" sensu:"proxy_entity_name"`
	ProxyRequests          *ProxyRequests       `pulumi:"proxyRequests,optional" sensu:"proxy_requests"`
	RoundRobin             *bool                `pulumi:"roundRobin,optional" sensu:"round_robin"`
	Subdues                []TimeWindowRepeated `pulumi:"subdues,optional" sensu:"subdues"`
	OutputMetricFormat     *string              `pulumi:"outputMetricFormat,optional" sensu:"output_metric_format"`
	OutputMetricHandlers   []string             `pulumi:"outputMetricHandlers,optional" sensu:"output_metric_handlers"`
	OutputMetricTags       []MetricTag          `pulumi:"outputMetricTags,optional" sensu:"output_metric_tags"`
	OutputMetricThresholds []MetricThreshold    `pulumi:"outputMetricThresholds,optional" sensu:"output_metric_thresholds"`
	EnvVars                []string             `pulumi:"envVars,optional" sensu:"env_vars"`
	Secrets                []SecretReference    `pulumi:"secrets,optional" sensu:"secrets"`
	MaxOutputSize          *int                 `pulumi:"maxOutputSize,optional" sensu:"max_output_size"`
	DiscardOutput          *bool                `pulumi:"discardOutput,optional" sensu:"discard_output"`
}

func (*CheckArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "CheckConfig", plural: "checks", namespaced: true}
}

func (c *CheckArgs) Annotate(a infer.Annotator) {
	a.Describe(&c.Command, "The command that the agent runs.")
	a.Describe(&c.Subscriptions, "The subscriptions of the agents that run the check.")
	a.Describe(&c.Interval, "How often, in seconds, to run the check. Set interval or cron.")
	a.Describe(&c.Cron, "A cron schedule for the check, such as \"*/5 * * * *\". Set interval or cron.")
	a.Describe(&c.Publish, "Whether Sensu schedules the check. If it is false, the check runs only when it is "+
		"requested or executed by hand.")
	a.Describe(&c.Handlers, "The handlers of the check's events.")
	a.Describe(&c.Pipelines, "The pipelines of the check's events, with type Pipeline and apiVersion core/v2.")
	a.Describe(&c.FallbackPipeline, "The fallback pipeline of the check's events.")
	a.Describe(&c.Timeout, "How long, in seconds, the command can run before the agent stops it.")
	a.Describe(&c.TTL, "How long, in seconds, a result is valid. Sensu creates an event if no new result arrives "+
		"in that time. It must be more than interval.")
	a.Describe(&c.TTLStatus, "The status of the event that Sensu creates when the TTL expires.")
	a.Describe(&c.Stdin, "Whether the agent writes the event, as JSON, to the command's standard input.")
	a.Describe(&c.LowFlapThreshold, "The percentage of state changes below which a check stops flapping.")
	a.Describe(&c.HighFlapThreshold, "The percentage of state changes above which a check is flapping.")
	a.Describe(&c.RuntimeAssets, "The names of the assets that the command needs.")
	a.Describe(&c.CheckHooks, "The hooks to run for each type of result.")
	a.Describe(&c.ProxyEntityName, "The name of the proxy entity that the results belong to.")
	a.Describe(&c.ProxyRequests, "Run the check once for each proxy entity that matches the attributes.")
	a.Describe(&c.RoundRobin, "Whether only one agent of each subscription runs the check at a time.")
	a.Describe(&c.Subdues, "Time windows in which Sensu does not schedule the check.")
	a.Describe(&c.OutputMetricFormat, "The format of the metrics in the output: nagios_perfdata, graphite_plaintext, "+
		"influxdb_line, opentsdb_line or prometheus_text.")
	a.Describe(&c.OutputMetricHandlers, "The handlers of the metrics from the output.")
	a.Describe(&c.OutputMetricTags, "Tags to add to the metrics from the output.")
	a.Describe(&c.OutputMetricThresholds, "Thresholds that set the status of the event from the metrics.")
	a.Describe(&c.EnvVars, "Environment variables for the command, such as \"RUBY_VERSION=2.5.0\".")
	a.Describe(&c.Secrets, "Environment variables for the command from Sensu secrets.")
	a.Describe(&c.MaxOutputSize, "The largest output, in bytes, that Sensu stores. It truncates larger output.")
	a.Describe(&c.DiscardOutput, "Whether the agent discards the output. It still extracts metrics from it.")
}

// CheckHook is a list of hooks that run for one type of result.
type CheckHook struct {
	Type  string   `pulumi:"type"`
	Hooks []string `pulumi:"hooks"`
}

func (h *CheckHook) Annotate(a infer.Annotator) {
	a.Describe(&h.Type, "The type of result: ok, warning, critical, unknown, non-zero, or an exit status from 1 "+
		"to 255.")
	a.Describe(&h.Hooks, "The names of the hooks to run.")
}

// MarshalJSON writes the hook list as Sensu does, an object with the type as its only key.
func (h CheckHook) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string][]string{h.Type: h.Hooks})
}

func (h *CheckHook) UnmarshalJSON(data []byte) error {
	var m map[string][]string
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	if len(m) != 1 {
		return fmt.Errorf("a check hook list must have one type, not %d", len(m))
	}
	for t, hooks := range m {
		h.Type, h.Hooks = t, hooks
	}
	return nil
}

// ProxyRequests runs a check for each proxy entity that matches the attributes.
type ProxyRequests struct {
	EntityAttributes []string `pulumi:"entityAttributes,optional" sensu:"entity_attributes"`
	Splay            *bool    `pulumi:"splay,optional" sensu:"splay"`
	SplayCoverage    *int     `pulumi:"splayCoverage,optional" sensu:"splay_coverage"`
}

func (r *ProxyRequests) Annotate(a infer.Annotator) {
	a.Describe(&r.EntityAttributes, "Sensu query expressions that an entity must match, such as "+
		"\"entity.entity_class == 'proxy'\".")
	a.Describe(&r.Splay, "Whether to spread the requests over the interval.")
	a.Describe(&r.SplayCoverage, "The percentage of the interval over which to spread the requests.")
}

// MetricTag is a tag for metrics.
type MetricTag struct {
	Name  string `pulumi:"name" sensu:"name"`
	Value string `pulumi:"value" sensu:"value"`
}

func (t *MetricTag) Annotate(a infer.Annotator) {
	a.Describe(&t.Name, "The name of the tag.")
	a.Describe(&t.Value, "The value of the tag, which can use tokens such as {{ .name }}.")
}

// MetricThreshold sets the status of an event from the value of a metric.
type MetricThreshold struct {
	Name       string                `pulumi:"name" sensu:"name"`
	Tags       []MetricTag           `pulumi:"tags,optional" sensu:"tags"`
	Thresholds []MetricThresholdRule `pulumi:"thresholds" sensu:"thresholds"`
	NullStatus *int                  `pulumi:"nullStatus,optional" sensu:"null_status"`
}

func (t *MetricThreshold) Annotate(a infer.Annotator) {
	a.Describe(&t.Name, "The name of the metric.")
	a.Describe(&t.Tags, "The tags that the metric must have.")
	a.Describe(&t.Thresholds, "The rules for the metric's value.")
	a.Describe(&t.NullStatus, "The status if the output does not have the metric.")
}

// MetricThresholdRule sets a status if a metric is outside a range.
type MetricThresholdRule struct {
	Min    *string `pulumi:"min,optional" sensu:"min"`
	Max    *string `pulumi:"max,optional" sensu:"max"`
	Status int     `pulumi:"status" sensu:"status"`
}

func (r *MetricThresholdRule) Annotate(a infer.Annotator) {
	a.Describe(&r.Min, "The status applies if the value is less than min.")
	a.Describe(&r.Max, "The status applies if the value is more than max.")
	a.Describe(&r.Status, "The status of the event, such as 1 for warning or 2 for critical.")
}
