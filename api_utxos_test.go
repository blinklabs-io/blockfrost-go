package blockfrost_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/demeter-run/blockfrost-go"
)

func TestUTXOEndpoints(t *testing.T) {
	for _, resource := range []string{"assets", "scripts"} {
		t.Run(resource, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/"+resource+"/abc/utxos" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				want := "count=2&order=desc&page=3"
				if resource == "assets" {
					want = "count=2&from=10&order=desc&page=3&to=20"
				}
				if r.URL.RawQuery != want {
					t.Errorf("query = %s, want %s", r.URL.RawQuery, want)
				}
				fmt.Fprint(w, `[{"address":"addr1","tx_hash":"tx","output_index":2,"amount":[{"unit":"lovelace","quantity":"42000000"}],"block":"block","block_height":10,"block_time":123,"data_hash":null,"inline_datum":null,"inline_datum_json":{"int":42},"reference_script_hash":"abc"}]`)
			}))
			defer s.Close()
			api := blockfrost.NewAPIClient(blockfrost.APIClientOptions{Server: s.URL})
			q := blockfrost.APIQueryParams{Count: 2, Page: 3, Order: "desc", From: "10", To: "20"}
			if resource == "assets" {
				got, err := api.AssetUTXOs(context.Background(), "abc", q)
				if err != nil {
					t.Fatal(err)
				}
				if len(got) != 1 {
					t.Fatalf("outputs: %v", got)
				}
				u := got[0]
				if u.Address != "addr1" || u.TxHash != "tx" || u.OutputIndex != 2 || u.Block != "block" || u.BlockHeight != 10 || u.BlockTime != 123 || u.DataHash != nil || u.InlineDatum != nil || u.ReferenceScriptHash == nil || *u.ReferenceScriptHash != "abc" || u.InlineDatumJSON == nil || len(u.Amount) != 1 || u.Amount[0].Quantity != "42000000" {
					t.Fatalf("output: %+v", u)
				}
			} else {
				got, err := api.ScriptUTXOs(context.Background(), "abc", q)
				if err != nil {
					t.Fatal(err)
				}
				if len(got) != 1 {
					t.Fatalf("outputs: %v", got)
				}
				u := got[0]
				if u.Address != "addr1" || u.TxHash != "tx" || u.OutputIndex != 2 || u.Block != "block" || u.DataHash != nil || u.InlineDatum != nil || u.ReferenceScriptHash != "abc" || len(u.Amount) != 1 || u.Amount[0].Unit != "lovelace" {
					t.Fatalf("output: %+v", u)
				}
			}
		})
	}
}

func TestAssetTransactionRange(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/assets/abc/transactions" || r.URL.Query().Get("from") != "10:2" || r.URL.Query().Get("to") != "20:3" {
			t.Errorf("request: %s", r.URL)
		}
		fmt.Fprint(w, `[]`)
	}))
	defer s.Close()
	api := blockfrost.NewAPIClient(blockfrost.APIClientOptions{Server: s.URL})
	if _, err := api.AssetTransactions(context.Background(), "abc", blockfrost.APIQueryParams{From: "10:2", To: "20:3"}); err != nil {
		t.Fatal(err)
	}
}

func TestProposalVoteCounted(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"voter":"cc_hot1test","voter_role":"constitutional_committee","vote":"yes","counted":true},{"counted":false}]`)
	}))
	defer s.Close()
	api := blockfrost.NewAPIClient(blockfrost.APIClientOptions{Server: s.URL})
	for _, byID := range []bool{false, true} {
		var votes []blockfrost.ProposalVote
		var err error
		if byID {
			votes, err = api.ProposalVotesByGovActionID(context.Background(), "gov_action1", blockfrost.APIQueryParams{})
		} else {
			votes, err = api.ProposalVotes(context.Background(), "tx", 0, blockfrost.APIQueryParams{})
		}
		if err != nil {
			t.Fatal(err)
		}
		if len(votes) != 2 || !votes[0].Counted || votes[1].Counted || votes[0].Voter != "cc_hot1test" {
			t.Fatalf("votes: %+v", votes)
		}
	}
}
