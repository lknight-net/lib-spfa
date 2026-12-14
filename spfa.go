package lib_spfa

import (
	"bytes"
	json2 "encoding/json/v2"
	"fmt"
	"io"
	"net/http"

	"github.com/lknight-net/lib-spfa/response_spfa"
)

const (
	api = "https://spfa.pro/api/"
)

type SPFAClient struct {
	APIKey     string
	HTTPClient *http.Client
}

func NewSPFAClient(client *http.Client, apiKey string) *SPFAClient {
	if client == nil {
		client = http.DefaultClient
	}

	return &SPFAClient{
		APIKey:     apiKey,
		HTTPClient: client,
	}
}

func (spfa *SPFAClient) FetchGetBalance() (*response_spfa.ResponseBalance, error) {
	type reqBalance struct {
		APIKey string `json:"api_key"`
	}

	reqB := &reqBalance{APIKey: spfa.APIKey}

	b, err := json2.Marshal(reqB)
	if err != nil {
		return nil, fmt.Errorf("lib-spfa/FetchGetBalance failed to marshal JSON request, error: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, api+"balance/", bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("lib-spfa/FetchGetBalance failed to create new request, error: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := spfa.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lib-spfa/FetchGetBalance: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("lib-spfa/FetchGetBalance failed to read all response body, error: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"lib-spfa/FetchGetBalance: unexpected status code %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	responseBalance := &response_spfa.ResponseBalance{}
	err = json2.Unmarshal(body, responseBalance)
	if err != nil {
		return nil, fmt.Errorf("lib-spfa/FetchGetBalance failed to unmarshal JSON response, error: %w", err)
	}

	return responseBalance, nil
}

func (spfa *SPFAClient) FetchGetCookie(fullFormat ...bool) (*response_spfa.ResponseCookieSuccessfully, *response_spfa.ResponseCookieFailed, error) {

	type reqCookie struct {
		APIKey     string `json:"api_key"`
		FullFormat bool   `json:"full_format,omitempty"`
	}

	var format bool

	if len(fullFormat) > 0 {
		format = fullFormat[0]
	}

	reqC := &reqCookie{
		APIKey:     spfa.APIKey,
		FullFormat: format,
	}

	b, err := json2.Marshal(reqC)
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchGetCookie failed to marshal JSON request, error: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, api+"cookies/", bytes.NewReader(b))
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchGetCookie failed to create new request, error: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := spfa.HTTPClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchGetCookie: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchGetCookie failed to read all response body, error: %w", err)
	}

	if resp.StatusCode != http.StatusOK {

		if resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusForbidden {
			responseCookie := &response_spfa.ResponseCookieFailed{}
			err := json2.Unmarshal(body, responseCookie)
			if err != nil {
				return nil, nil, fmt.Errorf("lib-spfa/FetchGetCookie failed to unmarshal JSON failed-response, error: %w", err)
			}
			return nil, responseCookie, nil
		}

		return nil, nil, fmt.Errorf(
			"lib-spfa/FetchGetCookie: unexpected status code %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	responseCookie := &response_spfa.ResponseCookieSuccessfully{}
	err = json2.Unmarshal(body, responseCookie)
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchGetCookie failed to unmarshal JSON response, error: %w", err)
	}

	return responseCookie, nil, nil
}

func (spfa *SPFAClient) FetchUnblockCookie(idCookie int, proxy ...string) (*response_spfa.ResponseUnblockCookie, *response_spfa.ResponseCookieFailed, error) {
	type reqCookie struct {
		ID     int    `json:"id"`
		APIKey string `json:"api_key"`
		Proxy  string `json:"proxy,omitempty"`
	}

	var p string

	if len(proxy) > 0 {
		p = proxy[0]
	}

	reqC := &reqCookie{
		ID:     idCookie,
		APIKey: spfa.APIKey,
		Proxy:  p,
	}

	b, err := json2.Marshal(reqC)
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchUnblockCookie failed to marshal JSON request, error: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, api+"unblock/", bytes.NewReader(b))
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchUnblockCookie failed to create new request, error: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := spfa.HTTPClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchUnblockCookie: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchUnblockCookie failed to read all response body, error: %w", err)
	}

	if resp.StatusCode != http.StatusAccepted {
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
			responseCookie := &response_spfa.ResponseCookieFailed{}
			err := json2.Unmarshal(body, responseCookie)
			if err != nil {
				return nil, nil, fmt.Errorf("lib-spfa/FetchUnblockCookie failed to unmarshal JSON failed-response, error: %w", err)
			}
			return nil, responseCookie, nil
		}

		return nil, nil, fmt.Errorf(
			"lib-spfa/FetchUnblockCookie: unexpected status code %d: %s",
			resp.StatusCode,
			string(body),
		)

	}

	responseCookie := &response_spfa.ResponseUnblockCookie{}
	err = json2.Unmarshal(body, responseCookie)
	if err != nil {
		return nil, nil, fmt.Errorf("lib-spfa/FetchUnblockCookie failed to unmarshal JSON response, error: %w", err)
	}

	return responseCookie, nil, nil
}
