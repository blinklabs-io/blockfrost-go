package blockfrost_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/blinklabs-io/blockfrost-go"
)

// serveJSON answers one path with a body taken from Blockfrost's Preview
// network.
func serveJSON(t *testing.T, path, body string) blockfrost.APIClient {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			t.Errorf("expected %s got %s", path, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	return blockfrost.NewAPIClient(blockfrost.APIClientOptions{Server: s.URL})
}

func TestEpochParametersMaxValSize(t *testing.T) {
	api := serveJSON(t, "/epochs/latest/parameters",
		`{"epoch":1501,"max_tx_size":16384,"max_val_size":"5000","min_fee_a":44}`)
	got, err := api.LatestEpochParameters(context.TODO())
	if err != nil {
		t.Fatal(err)
	}
	if got.MaxValSize == nil || *got.MaxValSize != "5000" {
		t.Fatalf("max_val_size: got %v, want 5000", got.MaxValSize)
	}
}

func TestNetworkSupplyTreasuryAndReserves(t *testing.T) {
	api := serveJSON(t, "/network", `{
		"supply": {
			"max": "45000000000000000",
			"total": "37710785610477364",
			"circulating": "30326713992151611",
			"locked": "447340115694799",
			"treasury": "7378760049810926",
			"reserves": "7289214389522636"
		},
		"stake": {"live": "1", "active": "1"}
	}`)
	got, err := api.Network(context.TODO())
	if err != nil {
		t.Fatal(err)
	}
	if got.Supply.Treasury != "7378760049810926" {
		t.Fatalf("treasury: got %q", got.Supply.Treasury)
	}
	if got.Supply.Reserves != "7289214389522636" {
		t.Fatalf("reserves: got %q", got.Supply.Reserves)
	}
}

func TestPoolBlocksEpoch(t *testing.T) {
	const id = "pool1a7h89sr6ymj9g2a9tm6e6dddghl64tp39pj78f6cah5ewgd4px0"
	api := serveJSON(t, "/pools/"+id,
		`{"pool_id":"`+id+`","blocks_minted":44937,"blocks_epoch":3}`)
	got, err := api.Pool(context.TODO(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.BlocksEpoch != 3 {
		t.Fatalf("blocks_epoch: got %d, want 3", got.BlocksEpoch)
	}
}

func TestProposalVotesCounted(t *testing.T) {
	const tx = "7817bbfb7e89a6183c2553c17d4fd972525f509c2b8112bd3c8aad65a4a247e6"
	api := serveJSON(t, "/governance/proposals/"+tx+"/0/votes", `[
		{"tx_hash":"`+tx+`","cert_index":0,"voter_role":"drep",
		 "voter":"drep1yfumfvh0nxnsxrzyg8yt55js2565w5ksq0sg4fgjv8qxfqshzlsy7",
		 "vote":"yes","counted":true},
		{"tx_hash":"`+tx+`","cert_index":1,"voter_role":"drep",
		 "voter":"drep1yfumfvh0nxnsxrzyg8yt55js2565w5ksq0sg4fgjv8qxfqshzlsy7",
		 "vote":"no","counted":false}
	]`)
	got, err := api.ProposalVotes(context.TODO(), tx, 0, blockfrost.APIQueryParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !got[0].Counted || got[1].Counted {
		t.Fatalf("counted: got %+v, want true then false", got)
	}
}
