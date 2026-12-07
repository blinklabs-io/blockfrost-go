<p align="center">
  <a href="https://blockfrost.io" target="_blank" align="center">
    <img src="https://blockfrost.io/images/logo.svg" width="280">
  </a>
  <br />
</p>

# Official Blockfrost SDK Client

[![Build status](https://github.com/demeter-run/blockfrost-go/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/demeter-run/blockfrost-go/actions/workflows/test.yml)
[![Go report card](https://goreportcard.com/badge/github.com/demeter-run/blockfrost-go)](https://goreportcard.com/report/github.com/demeter-run/blockfrost-go)
[![GoDoc](https://godoc.org/github.com/demeter-run/blockfrost-go?status.svg)](https://godoc.org/github.com/demeter-run/blockfrost-go)

## Getting started

To use this SDK, you first need to log in to [blockfrost.io](https://blockfrost.io), create your project and retrieve the API token.

<img src="https://i.imgur.com/smY12ro.png">

<br/>

Requires Go 1.26 or newer.

## Installation

`blockfrost-go` can be installed through go get

```console
$ go get github.com/demeter-run/blockfrost-go
```

Existing users should replace `github.com/blockfrost/blockfrost-go` imports with
`github.com/demeter-run/blockfrost-go`. The package name remains `blockfrost`.

## Usage

### Cardano API

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/demeter-run/blockfrost-go"
)

func main() {
	api := blockfrost.NewAPIClient(
		blockfrost.APIClientOptions{
            ProjectID: "YOUR_PROJECT_ID_HERE", // Exclude to load from env:BLOCKFROST_PROJECT_ID
        },
	)

	info, err := api.Info(context.TODO())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("API Info:\n\tUrl: %s\n\tVersion: %s", info.Url, info.Version)
}
```

### IPFS

```go
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/demeter-run/blockfrost-go"
)

var (
	fp = flag.String("file", "", "Path to file")
)

func main() {
	flag.Parse()
	// Load project_id from env:BLOCKFROST_IPFS_PROJECT_ID
	ipfs := blockfrost.NewIPFSClient(blockfrost.IPFSClientOptions{})

	ipo, err := ipfs.Add(context.TODO(), *fp)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("IPFS Object: %+v\n", ipo)

	// Pin item to avoid being garbage collected.
	pin, err := ipfs.Pin(context.TODO(), ipo.IPFSHash)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Pin: %+v", pin)
}
```

More examples of usage can be found in [`example`](https://github.com/demeter-run/blockfrost-go/tree/master/example) folder.

Supports [OpenAPI 0.1.93](https://github.com/demeter-run/blockfrost-openapi/blob/4f85107/openapi.yaml), including `ScriptUTXOs`, `AssetUTXOs`, asset transaction `From`/`To` filters, and proposal vote `Counted` status. Redeemer purposes include `vote` and `propose`.

## Developing

Set `BLOCKFROST_PROJECT_ID` env variable:

```
export BLOCKFROST_PROJECT_ID=<MAINNET_TOKEN>
```

To run specific test:

```
go test -run <name>
```

To run all tests, including the live Cardano and IPFS integration tests, set
`BLOCKFROST_PROJECT_ID` and `BLOCKFROST_IPFS_PROJECT_ID`, then run:

```
make test
```

To write a coverage profile, run `make coverage`. To open its HTML report, run
`make coverage-html`.

To generate missing .golden file

```
go test -gen
```

## License

Licensed under the [Apache License 2.0](https://opensource.org/licenses/Apache-2.0), see [`LICENSE`](https://github.com/demeter-run/blockfrost-go/blob/master/LICENSE)
