---
title: Sensu
meta_desc: Provides an overview of the Sensu provider for Pulumi.
layout: package
---

The Sensu provider manages the configuration of [Sensu Go](https://sensu.io/) through its API: checks, hooks, handlers,
filters, mutators, pipelines, assets, entities, silences, namespaces, users, API keys and RBAC.

Configure the provider with the URL of the Sensu backend API and an API key before you use it. See
[Installation & Configuration](./installation-configuration).

## Example

{{< chooser language "typescript,python,go,csharp" >}}
{{% choosable language typescript %}}

```typescript
import * as sensu from "pulumi-sensu";

const slack = new sensu.Handler("slack", {
    command: "sensu-slack-handler --channel '#alerts'",
    runtimeAssets: ["sensu/sensu-slack-handler"],
});

new sensu.Check("cpu", {
    command: "check-cpu-usage -w 75 -c 90",
    interval: 60,
    subscriptions: ["linux"],
    handlers: [slack.name],
});
```

{{% /choosable %}}
{{% choosable language python %}}

```python
import pulumi_sensu as sensu

slack = sensu.Handler("slack",
    command="sensu-slack-handler --channel '#alerts'",
    runtime_assets=["sensu/sensu-slack-handler"])

sensu.Check("cpu",
    command="check-cpu-usage -w 75 -c 90",
    interval=60,
    subscriptions=["linux"],
    handlers=[slack.name])
```

{{% /choosable %}}
{{% choosable language go %}}

```go
package main

import (
	"github.com/karlvr/pulumi-sensu/sdk/go/sensu"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		slack, err := sensu.NewHandler(ctx, "slack", &sensu.HandlerArgs{
			Command:       pulumi.String("sensu-slack-handler --channel '#alerts'"),
			RuntimeAssets: pulumi.StringArray{pulumi.String("sensu/sensu-slack-handler")},
		})
		if err != nil {
			return err
		}
		_, err = sensu.NewCheck(ctx, "cpu", &sensu.CheckArgs{
			Command:       pulumi.String("check-cpu-usage -w 75 -c 90"),
			Interval:      pulumi.Int(60),
			Subscriptions: pulumi.StringArray{pulumi.String("linux")},
			Handlers:      pulumi.StringArray{slack.Name},
		})
		return err
	})
}
```

{{% /choosable %}}
{{% choosable language csharp %}}

```csharp
using Pulumi;
using KarlVR.Pulumi.Sensu;

return await Deployment.RunAsync(() =>
{
    var slack = new Handler("slack", new HandlerArgs
    {
        Command = "sensu-slack-handler --channel '#alerts'",
        RuntimeAssets = { "sensu/sensu-slack-handler" },
    });

    new Check("cpu", new CheckArgs
    {
        Command = "check-cpu-usage -w 75 -c 90",
        Interval = 60,
        Subscriptions = { "linux" },
        Handlers = { slack.Name },
    });
});
```

{{% /choosable %}}
{{< /chooser >}}
