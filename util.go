package blockfrost

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"sync"

	"github.com/blinklabs-io/blockfrost-go/internal/version"
)

func handleAPIErrorResponse(res *http.Response) error {
	var err error
	switch res.StatusCode {
	case 400:
		br := BadRequest{}
		if err = json.NewDecoder(res.Body).Decode(&br); err != nil {
			return err
		}
		return &APIError{
			Response: br,
		}
	case 403:
		ua := UnauthorizedError{}
		if err = json.NewDecoder(res.Body).Decode(&ua); err != nil {
			return err
		}
		return &APIError{
			Response: ua,
		}
	case 404:
		nf := NotFound{}
		if err = json.NewDecoder(res.Body).Decode(&nf); err != nil {
			return err
		}
		return &APIError{
			Response: nf,
		}
	case 429:
		ol := OverusageLimit{}
		if err = json.NewDecoder(res.Body).Decode(&ol); err != nil {
			return err
		}
		return &APIError{
			Response: ol,
		}
	case 418:
		ab := AutoBanned{}
		if err = json.NewDecoder(res.Body).Decode(&ab); err != nil {
			return err
		}
		return &APIError{
			Response: ab,
		}
	case 500:
		ise := InternalServerError{}
		if err = json.NewDecoder(res.Body).Decode(&ise); err != nil {
			return err
		}
		return &APIError{
			Response: ise,
		}
	default:
		data, err := ioutil.ReadAll(res.Body)
		if err != nil {
			return err
		}
		return &APIError{
			Response: string(data),
		}
	}
}

func formatParams(v url.Values, query APIQueryParams) url.Values {
	if query.Count > 0 && query.Count <= 100 {
		v.Add("count", fmt.Sprintf("%d", query.Count))
	}
	if query.Page > 0 {
		v.Add("page", fmt.Sprintf("%d", query.Page))
	}
	if query.Order == "asc" || query.Order == "desc" {
		v.Add("order", query.Order)
	}
	if query.From != "" {
		v.Add("from", query.From)
	}
	if query.To != "" {
		v.Add("to", query.To)
	}

	return v
}

// formatDrepsParams adds the query parameters supported by /governance/dreps
// only. Kept separate from formatParams so other endpoints never emit them.
func formatDrepsParams(v url.Values, query APIQueryParams) url.Values {
	if query.OrderBy == "amount" {
		v.Add("order_by", query.OrderBy)
	}
	if query.Retired != nil {
		v.Add("retired", strconv.FormatBool(*query.Retired))
	}
	if query.Expired != nil {
		v.Add("expired", strconv.FormatBool(*query.Expired))
	}

	return v
}

func (c *apiClient) handleRequest(req *http.Request) (res *http.Response, err error) {
	req.Header.Add("project_id", c.projectId)

	userAgent := fmt.Sprintf("%s/%s", "blockfrost-go", version.String())
	req.Header.Set("User-Agent", userAgent)
	res, err = c.client.Do(req)
	if err != nil {
		return
	}

	if res.StatusCode != http.StatusOK {
		return res, handleAPIErrorResponse(res)
	}

	return res, nil
}

func (ip *ipfsClient) handleRequest(req *http.Request) (res *http.Response, err error) {
	req.Header.Add("project_id", ip.projectId)
	userAgent := fmt.Sprintf("%s/%s", "blockfrost-go", version.String())
	req.Header.Set("User-Agent", userAgent)
	res, err = ip.client.Do(req)
	if err != nil {
		return
	}

	if res.StatusCode != http.StatusOK {
		return res, handleAPIErrorResponse(res)
	}

	return res, nil
}

// getJSON requests path below the server and decodes the response into out.
func (c *apiClient) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	requestUrl, err := url.Parse(fmt.Sprintf("%s/%s", c.server, path))
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestUrl.String(), nil)
	if err != nil {
		return err
	}
	if query != nil {
		req.URL.RawQuery = query.Encode()
	}
	res, err := c.handleRequest(req)
	// handleRequest returns the response with its error on a non-200 status.
	if res != nil {
		defer res.Body.Close()
	}
	if err != nil {
		return err
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// pageParams encodes the paging parameters of a list endpoint. from and to
// are sent only to endpoints that accept them.
func pageParams(query APIQueryParams, withRange bool) url.Values {
	if !withRange {
		query.From = ""
		query.To = ""
	}
	return formatParams(url.Values{}, query)
}

// fetchAllPages pages through a list endpoint 100 items at a time. Each
// round fetches the next routines pages concurrently, and no further round
// starts once a page comes back short or fails, so a short listing costs at
// most one round of requests. A cancelled ctx stops the workers sending.
func fetchAllPages[T, R any](
	ctx context.Context,
	routines int,
	fetch func(context.Context, APIQueryParams) ([]T, error),
	wrap func([]T, error) R,
) <-chan R {
	if routines < 1 {
		routines = 1
	}
	ch := make(chan R, routines)
	go func() {
		defer close(ch)
		for first := 1; ; first += routines {
			var (
				wg   sync.WaitGroup
				mu   sync.Mutex
				done bool
			)
			for page := first; page < first+routines; page++ {
				wg.Add(1)
				go func(page int) {
					defer wg.Done()
					query := APIQueryParams{Count: 100, Page: page}
					items, err := fetch(ctx, query)
					if len(items) != query.Count || err != nil {
						mu.Lock()
						done = true
						mu.Unlock()
					}
					select {
					case ch <- wrap(items, err):
					case <-ctx.Done():
					}
				}(page)
			}
			wg.Wait()
			if done || ctx.Err() != nil {
				return
			}
		}
	}()
	return ch
}
