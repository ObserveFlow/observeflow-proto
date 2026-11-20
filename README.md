# observeflow-proto

The contract between ObserveFlow clients and the [ObserveFlow service](https://github.com/ObserveFlow/observeflow-server): the protobuf definitions and the Go code generated from them.

| Path | Contents |
|---|---|
| [observeflow/v1/observeflow.proto](observeflow/v1/observeflow.proto) | `observeflow.v1.ObserveFlowService` and its messages. The source of truth for the API. |
| `observeflow/v1/` | Generated Go messages, package `observeflowv1` |
| `observeflow/v1/observeflowv1connect/` | Generated Connect/gRPC client and handler |

## Using the generated Go code

```sh
go get github.com/ObserveFlow/observeflow-proto@latest
```

```go
import (
	observeflowv1 "github.com/ObserveFlow/observeflow-proto/observeflow/v1"
	"github.com/ObserveFlow/observeflow-proto/observeflow/v1/observeflowv1connect"
)
```

Go services should normally use the [Go SDK](https://github.com/ObserveFlow/observeflow-go) instead. Services in other languages can POST JSON to `/observeflow.v1.ObserveFlowService/Notify`; see the [API guide](https://github.com/ObserveFlow/observeflow-server/blob/main/docs/api.md).

## Changing the contract

You need Go 1.27 and `make`.

```sh
make tools      # once
# edit observeflow/v1/observeflow.proto
make generate   # regenerate the Go code; commit it with the .proto change
make lint
```

Pull requests are checked against `main` for breaking changes. After merging, tag a release (`vX.Y.Z`), then update [observeflow-go](https://github.com/ObserveFlow/observeflow-go) and [observeflow-server](https://github.com/ObserveFlow/observeflow-server) to it.
