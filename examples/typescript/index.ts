import * as sensu from "pulumi-sensu";

// A namespace for the team's resources
const ops = new sensu.Namespace("ops", { name: "ops" });

// Sends events to Slack, but only the first occurrence of each problem
const firstOccurrence = new sensu.EventFilter("first-occurrence", {
    namespace: ops.name,
    action: "allow",
    expressions: ["event.check.occurrences == 1"],
});

const slack = new sensu.Handler("slack", {
    namespace: ops.name,
    command: "sensu-slack-handler --channel '#alerts'",
    filters: ["is_incident", firstOccurrence.name],
    runtimeAssets: ["sensu/sensu-slack-handler"],
    secrets: [{ name: "SLACK_WEBHOOK_URL", secret: "slack-webhook-url" }],
});

// Checks for each Linux server
for (const [name, command] of Object.entries({
    cpu: "check-cpu-usage -w 75 -c 90",
    disk: "check-disk-usage -w 80 -c 90",
})) {
    new sensu.Check(name, {
        namespace: ops.name,
        name,
        command,
        interval: 60,
        subscriptions: ["linux"],
        handlers: [slack.name],
    });
}

// Read-only access to the namespace for the ops-viewers group
const viewer = new sensu.Role("viewer", {
    namespace: ops.name,
    rules: [{ verbs: ["get", "list"], resources: ["*"] }],
});

new sensu.RoleBinding("viewers", {
    namespace: ops.name,
    roleRef: { type: "Role", name: viewer.name },
    subjects: [{ type: "Group", name: "ops-viewers" }],
});

export const handler = slack.name;
