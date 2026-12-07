# Blockfrost Go SDK for Demeter.run

[![Build status](https://github.com/demeter-run/blockfrost-go/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/demeter-run/blockfrost-go/actions/workflows/test.yml)

A Go client for the Blockfrost API served by [Demeter.run](https://demeter.run/),
maintained in the [demeter-run organization](https://github.com/demeter-run).
Compatible with version **0.1.93** of the
[demeter-run/blockfrost-openapi specification](https://github.com/demeter-run/blockfrost-openapi/blob/4f85107/openapi.yaml).

Requires Go 1.26 or newer.

## Installation

```sh
go get github.com/demeter-run/blockfrost-go
```

The package name is `blockfrost`. When migrating from the original SDK, replace
`github.com/blockfrost/blockfrost-go` imports with
`github.com/demeter-run/blockfrost-go`.

## Getting started

1. Sign in to the [Demeter Console](https://console.demeter.run/) and create a
   Blockfrost port for your network.
2. Copy its API key and choose the matching network endpoint from the
   [Demeter Blockfrost documentation](https://demeter.run/docs/blockfrost).
3. Configure the client with that endpoint and key:

```sh
export DEMETER_BLOCKFROST_URL='https://cardano-preprod.blockfrost-m1.dmtr.host/api/v0'
export DEMETER_API_KEY='your-port-api-key'
```

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/demeter-run/blockfrost-go"
)

func main() {
	server := os.Getenv("DEMETER_BLOCKFROST_URL")
	apiKey := os.Getenv("DEMETER_API_KEY")
	if server == "" || apiKey == "" {
		log.Fatal("set DEMETER_BLOCKFROST_URL and DEMETER_API_KEY")
	}

	api := blockfrost.NewAPIClient(blockfrost.APIClientOptions{
		Server:    server,
		ProjectID: apiKey,
	})

	block, err := api.BlockLatest(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Latest block: %s (height %d)\n", block.Hash, block.Height)
}
```

`Server` selects the Demeter API endpoint, including the `/api/v0` prefix.
`ProjectID` sends the port's key in the `project_id` header. The example reads
both values from the environment; keep your actual key out of source code.

## API compatibility

The SDK includes the changes through Demeter's OpenAPI 0.1.93:

- `ScriptUTXOs` lists outputs holding a reference script.
- `AssetUTXOs` lists unspent outputs containing a native asset.
- `AssetTransactions` accepts `From` and `To` block-range filters.
- Proposal votes expose `Counted` status and CIP-129 committee voter IDs.
- Redeemer purposes include `vote` and `propose`.

See the [client interface](client.go) for SDK methods and the
[Demeter documentation](https://demeter.run/docs/blockfrost) for hosted endpoint
availability and service configuration.

## Development

```sh
make fmt-check
make vet
make test
```

`make test` runs all packages with the race detector, including live Cardano and
IPFS integration tests. Those tests use the SDK's built-in endpoint defaults
and require the corresponding `BLOCKFROST_PROJECT_ID` and
`BLOCKFROST_IPFS_PROJECT_ID` credentials. The `DEMETER_*` variables above configure
only the quickstart example; they do not retarget the integration tests.

Run a specific test with `go test -run '^TestName$'`. Use `make coverage` to write
a coverage profile and `make coverage-html` to open its HTML report. Missing
`.golden` fixtures can be generated with `go test -gen`.

## License

[Apache License 2.0](LICENSE).
