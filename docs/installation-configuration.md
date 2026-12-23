---
title: Sensu Installation & Configuration
meta_desc: How to install and configure the Sensu provider for Pulumi.
layout: package
---

## Installation

The Sensu provider is available as a package in these languages:

* JavaScript and TypeScript: [`pulumi-sensu`](https://www.npmjs.com/package/pulumi-sensu)
* Python: [`pulumi-sensu`](https://pypi.org/project/pulumi-sensu/)
* Go: [`github.com/karlvr/pulumi-sensu/sdk/go/sensu`](https://pkg.go.dev/github.com/karlvr/pulumi-sensu/sdk/go/sensu)
* .NET: [`KarlVR.Pulumi.Sensu`](https://www.nuget.org/packages/KarlVR.Pulumi.Sensu)

Pulumi downloads the provider plugin from the
[GitHub releases](https://github.com/karlvr/pulumi-sensu/releases) when a program first uses it.

## Authentication

Use an API key. Make a user for Pulumi, give it a role, and make a key with `sensuctl`:

```shell
sensuctl user create pulumi --password '…' --groups pulumi
sensuctl cluster-role-binding create pulumi --cluster-role cluster-admin --group pulumi
sensuctl api-key grant pulumi
```

The last command prints the key, as `Created: /api/core/v2/apikeys/<key>`. A smaller role than `cluster-admin` is
enough if Pulumi manages only some types of resources.

## Configuration

```shell
pulumi config set sensu:apiUrl https://sensu.example.com:8080
pulumi config set --secret sensu:apiKey <key>
```

| Setting | Environment variable | Description |
| --- | --- | --- |
| `sensu:apiUrl` | `SENSU_API_URL` | The URL of the Sensu backend API. Required. |
| `sensu:apiKey` | `SENSU_API_KEY` | An API key. Use it instead of a username and password. |
| `sensu:username` | `SENSU_USERNAME` | The username to sign in with. |
| `sensu:password` | `SENSU_PASSWORD` | The password to sign in with. |
| `sensu:namespace` | `SENSU_NAMESPACE` | The namespace of resources that do not set one. The default is `default`. |
| `sensu:trustedCaFile` | `SENSU_TRUSTED_CA_FILE` | A PEM file of certificate authorities to trust for the API's certificate. |
| `sensu:insecureSkipTlsVerify` | `SENSU_INSECURE_SKIP_TLS_VERIFY` | Do not verify the API's certificate. Use it only for tests. |
