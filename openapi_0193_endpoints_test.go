package blockfrost_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/blinklabs-io/blockfrost-go"
)

// previewServer answers path with a response recorded from Blockfrost's
// Preview network and checks the query string the client sent.
func previewServer(t *testing.T, path, query, fixture string) blockfrost.APIClient {
	t.Helper()
	body, err := os.ReadFile("testdata/preview/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			t.Errorf("path: got %s, want %s", r.URL.Path, path)
		}
		if r.URL.RawQuery != query {
			t.Errorf("query: got %q, want %q", r.URL.RawQuery, query)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(s.Close)
	return blockfrost.NewAPIClient(blockfrost.APIClientOptions{Server: s.URL})
}

func TestAssetUTXOs(t *testing.T) {
	const asset = "9fd4b32460b3f63e22e1f0c4eaaf9371e5f202902e213770126b4fcb000643b06f766f3738"
	api := previewServer(t, "/assets/"+asset+"/utxos", "count=1&from=263000&to=264000", "asset.json")
	got, err := api.AssetUTXOs(context.TODO(), asset, blockfrost.APIQueryParams{Count: 1, From: "263000", To: "264000"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d utxos, want 1", len(got))
	}
	u := got[0]
	if u.TxHash != "cc97a4e226e0dd3b7f01e9010feb5e30d743f15c761f49405b4d9bb60dbc19a3" || u.OutputIndex != 1 ||
		u.BlockHeight != 263771 || u.BlockTime != 1672156608 || u.ReferenceScriptHash != nil {
		t.Fatalf("unexpected utxo %+v", u)
	}
	datum, ok := u.InlineDatumJSON.(map[string]any)
	if !ok || datum["constructor"] == nil {
		t.Fatalf("inline_datum_json: got %v", u.InlineDatumJSON)
	}
}

func TestScriptUTXOs(t *testing.T) {
	const script = "fcaf4d39a15226279493c27b309d91630af0b98f3810d0d746dbfbdf"
	// The endpoint takes no block range, so From and To are not sent.
	api := previewServer(t, "/scripts/"+script+"/utxos", "count=1", "script.json")
	got, err := api.ScriptUTXOs(context.TODO(), script, blockfrost.APIQueryParams{Count: 1, From: "1", To: "2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ReferenceScriptHash != script || got[0].OutputIndex != 0 {
		t.Fatalf("unexpected utxos %+v", got)
	}
}

func TestAccountUTXOs(t *testing.T) {
	const stake = "stake_test1uq70zpxr7jdqxdlj895x9lvnwn9lrcknwpx8cswlld7x76gtzvrjp"
	api := previewServer(t, "/accounts/"+stake+"/utxos", "count=1", "account.json")
	got, err := api.AccountUTXOs(context.TODO(), stake, blockfrost.APIQueryParams{Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].TxHash != "a2ce9869632a537ff73837e203de61ad4ca8b082d4e27401e9335e855cf95068" ||
		got[0].TxIndex != 0 || len(got[0].Amount) < 2 {
		t.Fatalf("unexpected utxos %+v", got)
	}
}

func TestBlockTransactionsCBOR(t *testing.T) {
	const hash = "7dcff4343e7228879e0a4fd63c6f49281d37e37b59500a99b353db81d68fd290"
	for name, call := range map[string]struct {
		path  string
		fetch func(blockfrost.APIClient) ([]blockfrost.BlockTransactionCBOR, error)
	}{
		"latest": {"/blocks/latest/txs/cbor", func(api blockfrost.APIClient) ([]blockfrost.BlockTransactionCBOR, error) {
			return api.BlockLatestTransactionsCBOR(context.TODO(), blockfrost.APIQueryParams{Count: 1})
		}},
		"by number": {"/blocks/4123456/txs/cbor", func(api blockfrost.APIClient) ([]blockfrost.BlockTransactionCBOR, error) {
			return api.BlockTransactionsCBOR(context.TODO(), "4123456", blockfrost.APIQueryParams{Count: 1})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := call.fetch(previewServer(t, call.path, "count=1", "latestcbor.json"))
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].TxHash != hash || !strings.HasPrefix(got[0].CBOR, "84a8") {
				t.Fatalf("unexpected txs %+v", got)
			}
		})
	}
}

func TestPoolVotes(t *testing.T) {
	const pool = "pool19ta77tu28f3y7m6yjgnqlcs98ak6a0vvtlcn7mc52azpwr4l2xt"
	api := previewServer(t, "/pools/"+pool+"/votes", "count=2", "poolvotes.json")
	got, err := api.PoolVotes(context.TODO(), pool, blockfrost.APIQueryParams{Count: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].TxHash != "1b6cc33c4a1fe484b13b040527882d9ba9097a535dd196cdc0a60376c4cabd64" ||
		got[0].CertIndex != 0 || got[0].Vote != "yes" {
		t.Fatalf("unexpected votes %+v", got)
	}
}

func TestXpubAddress(t *testing.T) {
	const xpub = "d507c8f866691bd96e131334c355188b1a1d0b2fa0ab11545075aab332d77d9eb19657ad13ee581b56b0f8d744d66ca356b93d42fe176b3de007d53e9c4c4e7a"
	api := previewServer(t, "/utils/addresses/xpub/"+xpub+"/0/2", "", "xpub.json")
	got, err := api.XpubAddress(context.TODO(), xpub, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != 0 || got.Index != 2 ||
		got.Address != "addr_test1qpp397zh6cpjk9dwar9clxxaz0xmykqec83w8gzmh7wl5rsj922xhxkn6twlq2wn4q50q352annk3903tj00h45mgfms4gwxq2" {
		t.Fatalf("unexpected address %+v", got)
	}
}

// The new ...All pagers fetch MaxRoutines pages per round and start no
// further round once a page comes back short.
func TestPoolVotesAllStopsAfterTheShortRound(t *testing.T) {
	for name, tc := range map[string]struct {
		routines int
		sizes    map[string]int
		want     int
		requests int
	}{
		"one worker":    {1, map[string]int{"1": 100, "2": 7}, 107, 2},
		"three workers": {3, map[string]int{"1": 100, "2": 7}, 107, 3},
		"short first":   {10, map[string]int{"1": 4}, 4, 10},
	} {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				page := r.URL.Query().Get("page")
				items := make([]string, tc.sizes[page])
				for i := range items {
					items[i] = fmt.Sprintf(`{"tx_hash":"%s-%d","cert_index":0,"vote":"yes"}`, page, i)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte("[" + strings.Join(items, ",") + "]"))
			}))
			defer s.Close()
			api := blockfrost.NewAPIClient(blockfrost.APIClientOptions{Server: s.URL, MaxRoutines: tc.routines})
			total := 0
			for res := range api.PoolVotesAll(context.TODO(), "pool1x") {
				if res.Err != nil {
					t.Fatal(res.Err)
				}
				total += len(res.Res)
			}
			if total != tc.want {
				t.Fatalf("got %d votes, want %d", total, tc.want)
			}
			if got := int(requests.Load()); got != tc.requests {
				t.Fatalf("made %d requests, want %d", got, tc.requests)
			}
		})
	}
}

type closeTracker struct {
	io.ReadCloser
	closed *atomic.Bool
}

func (c closeTracker) Close() error {
	c.closed.Store(true)
	return c.ReadCloser.Close()
}

type trackingTransport struct{ closed *atomic.Bool }

func (tr trackingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	res, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		res.Body = closeTracker{res.Body, tr.closed}
	}
	return res, err
}

// An error response's body is closed, not left to leak the connection.
func TestNewEndpointsCloseErrorResponses(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"status_code":404,"error":"Not Found","message":"The requested component has not been found."}`))
	}))
	defer s.Close()
	var closed atomic.Bool
	api := blockfrost.NewAPIClient(blockfrost.APIClientOptions{
		Server: s.URL,
		Client: &http.Client{Transport: trackingTransport{&closed}},
	})
	if _, err := api.PoolVotes(context.TODO(), "pool1x", blockfrost.APIQueryParams{}); err == nil {
		t.Fatal("expected the 404 as an error")
	}
	if !closed.Load() {
		t.Fatal("error response body was not closed")
	}
}
