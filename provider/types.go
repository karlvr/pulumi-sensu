package provider

import "github.com/pulumi/pulumi-go-provider/infer"

// SecretReference sets an environment variable from a Sensu secret.
type SecretReference struct {
	Name   string `pulumi:"name" sensu:"name"`
	Secret string `pulumi:"secret" sensu:"secret"`
}

func (s *SecretReference) Annotate(a infer.Annotator) {
	a.Describe(&s.Name, "The name of the environment variable.")
	a.Describe(&s.Secret, "The name of the Sensu secret, from the secrets/v1 API, whose value the variable gets.")
}

// ResourceReference refers to another Sensu resource by its type and name.
type ResourceReference struct {
	Name       string `pulumi:"name" sensu:"name"`
	Type       string `pulumi:"type" sensu:"type"`
	APIVersion string `pulumi:"apiVersion" sensu:"api_version"`
}

func (r *ResourceReference) Annotate(a infer.Annotator) {
	a.Describe(&r.Name, "The name of the resource.")
	a.Describe(&r.Type, "The type of the resource, such as Pipeline or Handler.")
	a.Describe(&r.APIVersion, "The API version of the resource, such as core/v2.")
}

// TimeWindowWhen is a set of time windows for each day of the week.
type TimeWindowWhen struct {
	Days TimeWindowDays `pulumi:"days" sensu:"days"`
}

func (w *TimeWindowWhen) Annotate(a infer.Annotator) {
	a.Describe(&w.Days, "The time windows for each day.")
}

// TimeWindowDays are the time windows for each day of the week.
type TimeWindowDays struct {
	All       []TimeWindowTimeRange `pulumi:"all,optional" sensu:"all"`
	Sunday    []TimeWindowTimeRange `pulumi:"sunday,optional" sensu:"sunday"`
	Monday    []TimeWindowTimeRange `pulumi:"monday,optional" sensu:"monday"`
	Tuesday   []TimeWindowTimeRange `pulumi:"tuesday,optional" sensu:"tuesday"`
	Wednesday []TimeWindowTimeRange `pulumi:"wednesday,optional" sensu:"wednesday"`
	Thursday  []TimeWindowTimeRange `pulumi:"thursday,optional" sensu:"thursday"`
	Friday    []TimeWindowTimeRange `pulumi:"friday,optional" sensu:"friday"`
	Saturday  []TimeWindowTimeRange `pulumi:"saturday,optional" sensu:"saturday"`
}

func (d *TimeWindowDays) Annotate(a infer.Annotator) {
	a.Describe(&d.All, "Time windows that apply on every day.")
}

// TimeWindowTimeRange is a time window in one day.
type TimeWindowTimeRange struct {
	Begin string `pulumi:"begin" sensu:"begin"`
	End   string `pulumi:"end" sensu:"end"`
}

func (r *TimeWindowTimeRange) Annotate(a infer.Annotator) {
	a.Describe(&r.Begin, "The start of the window, such as 5:00 PM, with an optional time zone, such as "+
		"5:00 PM America/Vancouver. Times without a time zone are UTC.")
	a.Describe(&r.End, "The end of the window, in the same format as begin.")
}

// TimeWindowRepeated is a time window that can repeat.
type TimeWindowRepeated struct {
	Begin  string   `pulumi:"begin" sensu:"begin"`
	End    string   `pulumi:"end" sensu:"end"`
	Repeat []string `pulumi:"repeat,optional" sensu:"repeat"`
}

func (r *TimeWindowRepeated) Annotate(a infer.Annotator) {
	a.Describe(&r.Begin, "The start of the window, in RFC 3339 format, such as 2022-04-23T08:00:00-07:00.")
	a.Describe(&r.End, "The end of the window, in RFC 3339 format.")
	a.Describe(&r.Repeat, "When the window repeats: daily, weekdays, weekends, monthly, annually, or the name of a "+
		"day, such as monday.")
}
