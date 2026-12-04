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

	"github.com/blockfrost/blockfrost-go/internal/version"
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
	if err != nil {
		return err
	}
	defer res.Body.Close()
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

// fetchAllPages pages through a list endpoint 100 items at a time on
// c.routines workers, as the existing ...All methods do, and stops after the
// first short page or error.
func fetchAllPages[T, R any](
	ctx context.Context,
	routines int,
	fetch func(context.Context, APIQueryParams) ([]T, error),
	wrap func([]T, error) R,
) <-chan R {
	ch := make(chan R, routines)
	jobs := make(chan methodOptions, routines)
	quit := make(chan bool, 1)
	wg := sync.WaitGroup{}
	for i := 0; i < routines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				items, err := fetch(j.ctx, j.query)
				if len(items) != j.query.Count || err != nil {
					select {
					case quit <- true:
					default:
					}
				}
				ch <- wrap(items, err)
			}
		}()
	}
	go func() {
		defer close(ch)
		fetchNextPage := true
		for i := 1; fetchNextPage; i++ {
			select {
			case <-quit:
				fetchNextPage = false
			default:
				jobs <- methodOptions{ctx: ctx, query: APIQueryParams{Count: 100, Page: i}}
			}
		}
		close(jobs)
		wg.Wait()
	}()
	return ch
}
