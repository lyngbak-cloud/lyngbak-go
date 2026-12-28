# lyngbak-go

The official Go SDK for the [Miget](https://miget.com) PaaS REST API.

> Status: Synced to the current Miget API and verified against the live API with contract tests.

- Zero third-party dependencies (standard library only)
- Covers all 216 API operations in `openapi/openapi.json`
- Context-aware: every method takes a `context.Context`
- Typed errors with `errors.As` support
- Server-Sent Events streaming for live deployment logs

## Install

```sh
go get github.com/lyngbak-cloud/lyngbak-go
```

Requires Go 1.22 or newer.

## Authentication

The client authenticates with an API token (`miget_live_...`) created in the Miget dashboard, sent as `Authorization: Bearer <token>`.

```go
import "github.com/lyngbak-cloud/lyngbak-go"

// Explicit token:
client := lyngbak.New("miget_live_...")

// Or from the environment:
client, err := lyngbak.NewFromEnv()
```

`NewFromEnv` reads `MIGET_API_TOKEN` (required), `MIGET_WORKSPACE_ID` and
`MIGET_API_URL` (both optional). Options passed to `NewFromEnv` take
precedence over the environment.

Options:

```go
client := lyngbak.New(token,
    lyngbak.WithBaseURL("https://app.miget.com"), // default
    lyngbak.WithWorkspaceID("ws-uuid"),           // sets X-Workspace-Id on every request
    lyngbak.WithHTTPClient(httpClient),           // custom *http.Client
    lyngbak.WithUserAgent("my-tool/1.0"),         // custom User-Agent
)
```

## Workspaces

If your account belongs to multiple workspaces, select one with
`lyngbak.WithWorkspaceID(...)` or the `MIGET_WORKSPACE_ID` variable. Without it the API uses your default workspace.

## Quickstart

Provision a resource, create a project and an app, deploy it, and poll the
deployment:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/lyngbak-cloud/lyngbak-go"
)

func main() {
    ctx := context.Background()
    client, err := lyngbak.NewFromEnv()
    if err != nil {
        log.Fatal(err)
    }

    // 1. Provision a compute resource (a "Miget").
    res, err := client.Resources.Create(ctx, &lyngbak.CreateResourceRequest{
        PlanType:     "dev",
        PlanCodeName: "starter",
        RegionCode:   "eu-central-1",
    })
    if err != nil {
        log.Fatal(err)
    }

    // 2. Create a project.
    project, err := client.Projects.Create(ctx, &lyngbak.CreateProjectRequest{
        Name: "demo",
    })
    if err != nil {
        log.Fatal(err)
    }

    // 3. Create an app on the resource.
    app, err := client.Apps.Create(ctx, &lyngbak.CreateAppRequest{
        Label:            "Demo Web",
        Name:             "demo-web",
        ProjectID:        project.UUID,
        ResourceID:       res.UUID,
        Builder:          "auto",
        DeploymentMethod: "container_registry",
        DeploymentConfig: &lyngbak.AppDeploymentConfig{
            ImageURL: "docker.io/library/nginx",
            Tag:      "latest",
        },
        AppVars: []lyngbak.AppVarAttribute{
            {Key: "RAILS_ENV", Value: "production"},
        },
    })
    if err != nil {
        log.Fatal(err)
    }

    // 4. Trigger a deployment.
    if _, err := client.Apps.Deploy(ctx, app.UUID, nil); err != nil {
        log.Fatal(err)
    }

    // 5. Poll the latest deployment until it finishes.
    for {
        deployments, err := client.Deployments.List(ctx, app.UUID, nil)
        if err != nil {
            log.Fatal(err)
        }
        if len(deployments) > 0 {
            d := deployments[0]
            fmt.Println("deployment", d.UUID, "state:", d.State)
            if d.State == "completed" || d.State == "failed" || d.State == "cancelled" {
                break
            }
        }
        time.Sleep(5 * time.Second)
    }
}
```

## Error handling

Every non-2xx response is returned as a `*lyngbak.APIError` carrying the HTTP
status code and the parsed error payload. Both error body shapes used by the
API (`{"error": "..."}` and `{"errors": [...]}`) are parsed; unparseable
bodies are preserved raw.

```go
app, err := client.Apps.Get(ctx, uuid)
if err != nil {
    if lyngbak.IsNotFound(err) {
        // 404: app does not exist
    }
    var apiErr *lyngbak.APIError
    if errors.As(err, &apiErr) {
        fmt.Println(apiErr.StatusCode, apiErr.Message, apiErr.Errors)
    }
    return err
}
```

`Resources.Create` and `Resources.Update` can respond with a payment step
instead of a resource. These are returned as typed errors:

```go
res, err := client.Resources.Create(ctx, req)
var checkout *lyngbak.CheckoutRequiredError
var pending *lyngbak.PaymentPendingError
switch {
case errors.As(err, &checkout):
    fmt.Println("complete payment at", checkout.CheckoutURL)
case errors.As(err, &pending):
    fmt.Println("payment pending, order", pending.OrderID)
case err != nil:
    return err
}
```

## Deployment logs

Stored logs (plain text):

```go
logs, err := client.Deployments.Logs(ctx, appUUID, deploymentID)
fmt.Print(logs)
```

Live logs over Server-Sent Events; the callback is invoked once per `data:`
line until the server closes the stream, the context is cancelled, or the
callback returns an error:

```go
ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
defer cancel()

err := client.Deployments.StreamLogs(ctx, appUUID, deploymentID, func(line string) error {
    fmt.Println(line)
    return nil // return an error to stop streaming early
})
```

Note: a custom `http.Client` with a `Timeout` set will also cut off
long-lived streams; prefer context deadlines.

## Runtime logs

```go
logs, err := client.Apps.Logs(ctx, appUUID, &lyngbak.RuntimeLogsOptions{Limit: 200})
if err != nil {
    return err
}
if logs.LogStorage == "off" {
    fmt.Println("logs are not stored")
}
for _, line := range logs.Entries {
    fmt.Println(line.At, line.Level, line.Message)
}
```

`client.Services.Logs` and `client.Addons.Logs` read database logs the same way.

## Log receivers

A receiver gets a copy of the workspace's logs. Credentials are write-only:
a returned receiver only names the fields that are set.

```go
receiver, err := client.LogReceivers.Create(ctx, &lyngbak.CreateLogReceiverRequest{
    Name:     "search",
    Endpoint: "https://search.example.com:9200",
    Settings: &lyngbak.LogReceiverSettingsRequest{Index: lyngbak.Ptr("logs-{app}")},
    Credentials: &lyngbak.LogReceiverCredentialsRequest{
        Type:     "basic",
        Username: "writer",
        Password: os.Getenv("SEARCH_PASSWORD"),
    },
})

_, err = client.LogRouting.Update(ctx, &lyngbak.UpdateLogRoutingRequest{
    Cells: []lyngbak.LogRoutingSetting{
        {Level: "app", UUID: appUUID, Column: receiver.UUID, Value: "off"},
        {Level: "app", UUID: appUUID, Column: lyngbak.LogStorageColumn, Value: "inherit"},
    },
})
```

Updating a receiver changes only the fields that are set:

- To clear `Endpoint`, `TargetAppUUID`, `TargetScheme`, `CACertificate` or
  `TLSServerName`, set it to `lyngbak.Ptr("")`, and `TargetPort` to
  `lyngbak.Ptr(0)`. They are sent as `null`. Moving between a public endpoint
  and an application means clearing the fields of the old destination.
- Credentials are replaced as a whole. All of them are needed again when the
  change affects where the logs go or how TLS is checked.
- The API returns only the credential type and the names of the fields that are
  set, so `region`, `service` and the username cannot be read back.
- A caller limited to some projects gets only `UUID` and `Name`; `Enabled`,
  `DefaultOn`, `Settings` and `Credentials` are nil.

`client.LogRouting.Get` returns one page of rows, 100 by default; read
`Pagination` for the total. A database of an application has a row only when it
has a setting of its own or differs from the application. When a change is
refused, `APIError.RefusedCells` names each refused cell with its reason.

The credentials of a request are left out when it is formatted with `fmt` or
logged with `log/slog` as a value of its own. Request types marshal to JSON with
their secrets, so do not log their JSON, or a value that contains them. In
errors from `Create` and `Update`, submitted credentials are redacted: values of
8 characters or more everywhere, shorter ones only as whole words.

## Optional fields

Optional boolean and numeric request fields are pointers so that `false`/`0`
can be sent explicitly. Use the `lyngbak.Ptr` helper:

```go
_, err := client.Apps.Update(ctx, uuid, &lyngbak.UpdateAppRequest{
    Maintenance: lyngbak.Ptr(true),
    RAMSize:     lyngbak.Ptr(512.0),
})
```

Optional string fields use `omitempty`; an empty string is not sent. String
fields the server lets you clear (for example `UpdateProjectRequest.Description`)
are `*string`, so `lyngbak.Ptr("")` sends an empty string.

## Services and methods

| Service | Methods |
|---|---|
| `client.Apps` | `List`, `Create`, `Get`, `Update`, `Delete`, `UpdateState`, `UpdateSecurity`, `Clone`, `Deploy`, `UpdateDeployment`, `Activity`, `UpdateScalingProfile`, `UpdateHealthChecks`, `SetProjectSecretFilesEnabled`, `Logs` |
| `client.Projects` | `List`, `Create`, `Get`, `Update`, `Delete`, `ListApps`, `AssignResource`, `UnassignResource`, `CreateRestriction`, `DeleteRestriction` |
| `client.ProjectVars` | `List`, `Create`, `Update`, `Delete` |
| `client.Resources` | `List`, `Create`, `Get`, `Update`, `Delete`, `UpdateLabels` |
| `client.Services` | `List`, `Create`, `Get`, `Update`, `Delete`, `UpdateState`, `MountApp`, `UnmountApp`, `RotatePassword`, `Backups`, `RestoreBackup`, `ResetDatabase`, `CreateReplica`, `PromoteReplica`, `PromoteExternalReplica`, `Logs` |
| `client.Buckets` | `List`, `Create`, `Get`, `Update`, `Delete`, `UpdatePolicy`, `DeletePolicy`, `UpdateACL`, `DeleteACL` |
| `client.BucketObjects` | `List`, `GenerateUploadURL`, `GenerateDownloadURL`, `CreateFolder`, `Delete`, `Rename` |
| `client.Addons` | `List`, `Create`, `Get`, `Update`, `Delete`, `UpdateState`, `RotatePassword`, `Backups`, `RestoreBackup`, `ResetDatabase`, `CreateReplica`, `PromoteReplica`, `PromoteExternalReplica`, `Logs` |
| `client.Deployments` | `List`, `Get`, `Logs`, `StreamLogs`, `Cancel`, `Rollback` |
| `client.Domains` | `List`, `Create`, `Get`, `Update`, `Delete`, `Verify` |
| `client.Vars` | `List`, `Create`, `Update`, `Delete`, `SetProjectVariablesEnabled` |
| `client.Cronjobs` | `List`, `Create`, `Get`, `Update`, `Delete`, `StreamLogs` |
| `client.Ports` | `List`, `Create`, `Get`, `Delete`, `ExposePublicly`, `MakePrivate` |
| `client.Users` | `Me` |
| `client.SSHKeys` | `List`, `Create`, `Get`, `Delete` |
| `client.Credits` | `Get` |
| `client.Plans` | `List` |
| `client.Regions` | `List` |
| `client.Components` | `List` |
| `client.RegistryCredentials` | `List`, `Create`, `Get`, `Update`, `Delete` |
| `client.SecretFiles` | `List`, `Create`, `Get`, `Update`, `Delete` |
| `client.ProjectSecretFiles` | `List`, `Create`, `Get`, `Update`, `Delete` |
| `client.GitCredentials` | `List`, `Get` |
| `client.StaticSites` | `List`, `Create`, `Get`, `Update`, `Delete`, `UpdateDeployment`, `Deploy`, `ListDeployments`, `CancelDeployment`, `RollbackDeployment`, `ListFiles`, `ListDomains`, `CreateDomain`, `GetDomain`, `UpdateDomain`, `DeleteDomain`, `VerifyDomain` |
| `client.PreviewEnvironments` | `GetConfig`, `UpdateConfig`, `List`, `Get`, `Delete`, `Redeploy` |
| `client.Stacks` | `List`, `Create`, `Analyze`, `Get`, `Update`, `Delete`, `Deploy`, `UpdateDeployment`, `ListDeployments`, `GetDeployment` |
| `client.Webhooks` | `List`, `Create`, `Get`, `Update`, `Delete`, `Test`, `ListDeliveries`, `RetryDelivery` |
| `client.LogReceivers` | `List`, `Create`, `Get`, `Update`, `Delete`, `Test`, `Retry` |
| `client.LogRouting` | `Get`, `Update` |
| `client.VPCs` | `List`, `Create`, `Get`, `Update`, `Delete`, `ListSubnets`, `CreateSubnet`, `GetSubnet`, `DeleteSubnet`, `ListAttachments`, `CreateAttachment`, `GetAttachment`, `DeleteAttachment` |
| `client.VPN` | `ListGateways`, `CreateGateway`, `GetGateway`, `DeleteGateway`, `ListUsers`, `CreateUser`, `GetUser`, `DeleteUser`, `GetUserConfig`, `ListPeerRoutes`, `CreatePeerRoute`, `GetPeerRoute`, `DeletePeerRoute`, `ApplyPeerRoutes`, `ListSiteConnections`, `CreateSiteConnection`, `GetSiteConnection`, `DeleteSiteConnection` |

`routes_test.go` checks that all 216 routes in `openapi/openapi.json` are
implemented and that each SDK method calls the exact HTTP method and path.

## Live tests

Contract tests that exercise the real API are behind the `live` build tag and
are skipped unless `MIGET_LIVE=1` is set. They run only against a
non-production Miget API (the production host `app.miget.com` is refused) and
the workspace you point them at, and create and delete real resources there:

```sh
MIGET_LIVE=1 \
MIGET_API_URL=<non-production API base URL> \
MIGET_API_TOKEN=<token> \
MIGET_WORKSPACE_ID=<workspace id> \
go test -tags live ./...
```

When `MIGET_API_URL` is not an allowed non-production URL the tests exit
without running anything.

## License

MIT, see [LICENSE](LICENSE).
