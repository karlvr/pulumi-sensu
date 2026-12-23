# Sensu provider for Pulumi

A [Pulumi](https://www.pulumi.com/) provider for [Sensu Go](https://sensu.io/). It manages the configuration of Sensu
through its API: checks, hooks, handlers, filters, mutators, pipelines, assets, entities, silences, namespaces, users,
API keys and RBAC.

It is a native provider, written with [pulumi-go-provider](https://github.com/pulumi/pulumi-go-provider), and it has
SDKs for TypeScript and JavaScript, Python, Go and .NET.

## Resources

| Resource | Sensu API type |
| --- | --- |
| `Asset` | core/v2 Asset |
| `Check` | core/v2 CheckConfig |
| `Entity` | core/v2 Entity, for proxy entities |
| `EventFilter` | core/v2 EventFilter |
| `Handler` | core/v2 Handler |
| `Hook` | core/v2 HookConfig |
| `Mutator` | core/v2 Mutator |
| `Namespace` | core/v2 Namespace |
| `Pipeline` | core/v2 Pipeline |
| `Silenced` | core/v2 Silenced |
| `Role`, `RoleBinding` | core/v2 Role, RoleBinding |
| `ClusterRole`, `ClusterRoleBinding` | core/v2 ClusterRole, ClusterRoleBinding |
| `User` | core/v2 User |
| `ApiKey` | core/v2 APIKey |
| `Tessen` | core/v2 TessenConfig |
| `TcpStreamHandler` | pipeline/v1 TCPStreamHandler |
| `SumoLogicMetricsHandler` | pipeline/v1 SumoLogicMetricsHandler |

It does not manage the commercial APIs yet, such as secrets/v1, authentication/v2 and federation/v1.

## Installing

The SDKs are not on npm, PyPI or NuGet yet. Add the provider to a Pulumi project with `pulumi package add`. It
generates an SDK for the project's language in `sdks`, and records the package in `Pulumi.yaml`. In a TypeScript
project, the SDK is the dependency `pulumi-sensu`.

From a GitHub release, which has the provider for each platform:

```shell
pulumi plugin install resource sensu 0.1.0 --server github://api.github.com/karlvr
pulumi package add sensu@0.1.0
```

Run `pulumi plugin install` outside the project's directory, as Pulumi ignores `--server` in a project that already
lists the package. Only the first machine needs it. On other machines, such as CI, Pulumi downloads the provider from
the release when it needs it.

From the source, which needs Go, as Pulumi builds the provider:

```shell
pulumi package add github.com/karlvr/pulumi-sensu.git/cmd/pulumi-resource-sensu@v0.1.0
```

Without a version, Pulumi uses the latest release.

A Go program can also use the SDK in this repository:

```shell
go get github.com/karlvr/pulumi-sensu/sdk@v0.1.0
```

## Configuration

| Setting | Environment variable | Description |
| --- | --- | --- |
| `sensu:apiUrl` | `SENSU_API_URL` | The URL of the Sensu backend API, such as `https://sensu.example.com:8080`. Required. |
| `sensu:apiKey` | `SENSU_API_KEY` | An API key. Use it instead of a username and password. |
| `sensu:username` | `SENSU_USERNAME` | The username to sign in with. |
| `sensu:password` | `SENSU_PASSWORD` | The password to sign in with. |
| `sensu:namespace` | `SENSU_NAMESPACE` | The namespace of resources that do not set one. The default is `default`. |
| `sensu:trustedCaFile` | `SENSU_TRUSTED_CA_FILE` | A PEM file of certificate authorities to trust for the API's certificate. |
| `sensu:insecureSkipTlsVerify` | `SENSU_INSECURE_SKIP_TLS_VERIFY` | Do not verify the API's certificate. Use it only for tests. |

An API key is the best way to authenticate a program. Make a user for Pulumi, give it a role, and make a key:

```shell
sensuctl user create pulumi --password '…' --groups pulumi
sensuctl cluster-role-binding create pulumi --cluster-role cluster-admin --group pulumi
sensuctl api-key grant pulumi
```

Then set the key as a secret:

```shell
pulumi config set sensu:apiUrl https://sensu.example.com:8080
pulumi config set --secret sensu:apiKey <key>
```

## Example

```typescript
import * as sensu from "pulumi-sensu";

// The latest version of the asset in Bonsai
const slackHandler = new sensu.Asset("sensu-slack-handler", {
    name: "sensu/sensu-slack-handler",
    bonsai: {},
});

const slack = new sensu.Handler("slack", {
    command: "sensu-slack-handler --channel '#alerts'",
    runtimeAssets: [slackHandler.name],
});

new sensu.Check("cpu", {
    name: "cpu",
    command: "check-cpu-usage -w 75 -c 90",
    interval: 60,
    subscriptions: ["linux"],
    handlers: [slack.name],
});
```

[examples/typescript](examples/typescript) has a longer example.

## Behaviour

- **Names.** The `name` of a resource defaults to the Pulumi resource name with a random suffix, as Pulumi does for
  other providers. Set `name` to use an exact name. Changing `name` or `namespace` replaces the resource.
- **Configuration.** A change to the configuration of the provider, or to its version, updates the provider. Only a
  change to `namespace` replaces the provider, and so replaces its resources. The values of the environment variables
  do not go into the state.
- **Bonsai.** An `Asset` that sets `bonsai` gets its builds and its `io.sensu.bonsai` annotations from
  [Bonsai](https://bonsai.sensu.io), as `sensuctl asset add` does. `bonsai.asset` defaults to the `name` of the asset.
  With `bonsai.version`, the asset stays at that version. Without it, the asset has the latest version, which the
  provider chooses as `sensuctl` does, so a preview shows a new version as a change and an update installs it. The
  provider uses Bonsai for a new or changed version, and for the latest version of an asset without a version. When
  Bonsai is down, an asset without a version keeps the version that it has, with a warning.
- **IDs.** The ID of a resource in a namespace is `namespace/name`, such as `default/cpu`. The ID of a resource without
  a namespace, such as a cluster role or a user, is its name. Use these IDs with `pulumi import`.
- **Existing resources.** Creating a resource that exists in Sensu fails, so that Pulumi does not take over a resource
  by mistake. Import it instead.
- **Refresh.** A refresh shows the changes made outside Pulumi. It ignores the empty values, such as `false` or `[]`,
  that Sensu adds for fields that the program does not set.
- **Users.** Sensu cannot delete users, so deleting a `User` disables it. Creating a `User` with the name of a disabled
  user enables it again. Sensu does not return passwords, so a refresh does not show changes to them.
- **API keys.** The ID of an `ApiKey` is the SHA-256 hash of the key, so that the ID does not show the key. The key is a
  secret output. To import a key, use the key itself as the ID.
- **Silences.** Sensu names a silence `subscription:check`, with `*` for the part that is not set. Changing the
  subscription or the check replaces the silence.
- **Entities.** Use `Entity` for proxy entities. Agents manage their own entities.
- **Tessen.** There is only one Tessen configuration. Deleting the `Tessen` resource opts in again.

## Development

You need Go, the Pulumi CLI and Docker.

```shell
make build     # builds bin/pulumi-resource-sensu
make test      # runs the unit tests
make e2e       # tests every resource against a Sensu backend in Docker
make sdks      # generates the SDKs in sdk
```

`mise.toml` and `.pulumi-version` set the version of the Pulumi CLI, because the generated SDKs depend on it. Use the
same version when you generate the SDKs, or the test workflow fails.

To use a local build in a Pulumi program, put `bin` first on your `PATH`, or run `make install`.

## Releasing

```shell
scripts/release.sh 0.1.0
git push origin HEAD v0.1.0 sdk/v0.1.0
```

The script generates the SDKs with the version, commits them and tags the commit. The `v` tag starts the release
workflow, which builds the provider for each platform and attaches it to a GitHub release. The `sdk/v` tag is the
version of the Go SDK's module.

The workflow does not publish the SDKs to npm, PyPI or NuGet yet. The SDKs in `sdk` are kept up to date, and the
names in `provider.go` (`pulumi-sensu`, `pulumi_sensu` and `KarlVR.Pulumi.Sensu`) are free, so that a later release
can publish them.

## Licence

Apache 2.0. See [LICENSE](LICENSE).
