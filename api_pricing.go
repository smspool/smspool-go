/*
SMSPool API

Every endpoint accepts its parameters as form fields (POST) or query parameters (GET). A JSON object body (`Content-Type: application/json`) works too: its top-level fields are read as parameters; a parameter that is also in the query string or form body wins.  Authenticate with your API key from https://www.smspool.net/my/settings as a bearer token: `Authorization: Bearer <key>`. A `key` field in a POST body works too. Keep the key out of the URL: a URL is saved in browser history and can be recorded by proxies and logs on the way to us.  Use of the API is subject to the [Terms of Service](https://www.smspool.net/tos#api). Article 11 covers API use: sanctions and geographic restrictions, what you must require of your own users if you resell the service, and the safekeeping of keys.  ## Errors  An error answers with `success: 0`, a human-readable `message` and, where the API can name the cause, a machine-readable `type`. Check `type`, not the text of `message`. Parameter and key errors also carry `errors`, one entry per problem (`message`, `param`, `type`); the top-level `message` and `type` repeat the API key's entry when there is one, otherwise the first.  | `type` | HTTP | Meaning | | --- | --- | --- | | `MISSING_PARAMETER` | 400 | A required parameter was not sent | | `INVALID_PARAMETER` | varies | A parameter has a value the endpoint cannot use | | `INVALID_POOL` | 400 | `/purchase/sms`: the `pool` name does not exist | | `INVALID_KEY` | 401 / 403 | The API key is malformed (401) or unknown or revoked (403) | | `API_KEY_SCOPE` | 403 | The API key is not allowed to call this endpoint, or not from this IP address | | `RATE_LIMITED` | 429 | Too many requests; wait for the `Retry-After` header's seconds | | `IDEMPOTENCY_IN_PROGRESS` | 409 | The first request with this `Idempotency-Key` has not finished |  Endpoints add their own types (for example `OUT_OF_STOCK`). Older errors may have no `type`.  ## Idempotent purchases  `/purchase/sms`, `/purchase/rental`, `/esim/purchase` and `/voucher/generate` accept an optional `Idempotency-Key` header (or an `idempotency_key` parameter): 1 to 128 printable ASCII characters that you choose, unique per purchase, for example a UUID. If a request times out, send it again with the same key:  - the first request runs normally; - a repeat within 24 hours answers with the first request's status and body and the header `Idempotent-Replay: true`, and buys nothing; - a repeat while the first is still running answers `409` with `type: IDEMPOTENCY_IN_PROGRESS`; retry shortly.  A request that bought nothing (`success: 0`) does not use up its key, so it can be retried with the same one. A key belongs to your account and the endpoint. Requests without a key behave as they always have.  ## MCP server for AI assistants  `https://api.smspool.net/mcp` is a [Model Context Protocol](https://modelcontextprotocol.io) server: connect an AI assistant or agent to it (Claude, Cursor, VS Code and other MCP clients) and it can look up services and prices, order numbers, read the SMS codes and manage rentals for you.  Add it as a remote server (transport: Streamable HTTP) and send your API key as the header `Authorization: Bearer <key>`. In Claude Code, for example:  ``` claude mcp add --transport http smspool https://api.smspool.net/mcp --header \"Authorization: Bearer <key>\" ```  Or in a client that reads a JSON configuration:  ```json {\"mcpServers\": {\"smspool\": {\"type\": \"http\", \"url\": \"https://api.smspool.net/mcp\", \"headers\": {\"Authorization\": \"Bearer <key>\"}}}} ```  Give the assistant its own key rather than your main one: create one under [API keys](https://www.smspool.net/my/api_key) with the scope **Orders** (it can buy, cancel and refund) or **Read only** (it can look but not spend), and revoke it there when you are done. Without a key the catalog and price tools still work.  | Tools | What they do | Key | | --- | --- | --- | | `list_countries`, `search_services`, `list_pools`, `get_price`, `suggest_countries`, `check_stock`, `list_rentals`, `get_rental_pricing` | Catalog, prices and stock | none | | `get_balance`, `list_active_orders`, `get_order_history`, `check_order`, `list_my_rentals`, `get_rental_status`, `get_rental_messages` | Your balance, orders, SMS codes and rentals | Read only | | `order_sms`, `cancel_order`, `resend_sms`, `order_rental`, `extend_rental`, `refund_rental` | Buy, cancel and refund; these spend or return balance | Orders |  Each tool runs the API endpoint of the same purpose, so prices, rate limits, key scopes and IP allowlists are the same as for the API itself. The tools that change something are marked as such, so a client can ask you before it runs them. Deposits, account settings and API keys cannot be reached through the MCP server.  ## Webhooks  Instead of polling `/sms/check`, set a webhook URL under Settings → Developer and receive each SMS as a signed JSON `POST`. The events are listed under Webhooks below; setup, retries and signature checks are described in [How to set up webhooks](https://www.smspool.net/article/how-to-setup-webhooks-for-smspool-ec19b80ade92).  ## Health check  `GET /up` needs no key and answers `200 {\"status\":\"ok\",...}` or `503 {\"status\":\"degraded\",...}`.

API version: 1.0
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package smspool

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
)


type PricingAPI interface {

	/*
	RequestPrice Retrieve specific price & Success Rate

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiRequestPriceRequest
	*/
	RequestPrice(ctx context.Context) ApiRequestPriceRequest

	// RequestPriceExecute executes the request
	//  @return interface{}
	RequestPriceExecute(r ApiRequestPriceRequest) (interface{}, *http.Response, error)

	/*
	RequestPricing Retrieve all pricing

	Retrieves prices, optionally filtered by country, service, pool and maximum price (`max_price` is rounded to two decimals).

Without any filter the response is the full catalog (about 20 MB), rebuilt once an hour. It is sent with `ETag`, `Last-Modified` and `Cache-Control` headers: send `If-None-Match` (or `If-Modified-Since`) with your next request and you get `304 Not Modified` with no body while the catalog has not changed.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiRequestPricingRequest
	*/
	RequestPricing(ctx context.Context) ApiRequestPricingRequest

	// RequestPricingExecute executes the request
	//  @return interface{}
	RequestPricingExecute(r ApiRequestPricingRequest) (interface{}, *http.Response, error)
}

// PricingAPIService PricingAPI service
type PricingAPIService service

type ApiRequestPriceRequest struct {
	ctx context.Context
	ApiService PricingAPI
	country *string
	service *string
	pool *string
	skipSuccessRate *string
}

// Country retrieved from &#39;&#39;Country list\\\&quot; endpoint
func (r ApiRequestPriceRequest) Country(country string) ApiRequestPriceRequest {
	r.country = &country
	return r
}

// Service retrieved from &#39;&#39;Service list\\\&quot; endpoint
func (r ApiRequestPriceRequest) Service(service string) ApiRequestPriceRequest {
	r.service = &service
	return r
}

// Pool retrieved from &#39;&#39;Pool list\\\&quot; endpoint
func (r ApiRequestPriceRequest) Pool(pool string) ApiRequestPriceRequest {
	r.pool = &pool
	return r
}

func (r ApiRequestPriceRequest) SkipSuccessRate(skipSuccessRate string) ApiRequestPriceRequest {
	r.skipSuccessRate = &skipSuccessRate
	return r
}

func (r ApiRequestPriceRequest) Execute() (interface{}, *http.Response, error) {
	return r.ApiService.RequestPriceExecute(r)
}

/*
RequestPrice Retrieve specific price & Success Rate

 @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
 @return ApiRequestPriceRequest
*/
func (a *PricingAPIService) RequestPrice(ctx context.Context) ApiRequestPriceRequest {
	return ApiRequestPriceRequest{
		ApiService: a,
		ctx: ctx,
	}
}

// Execute executes the request
//  @return interface{}
func (a *PricingAPIService) RequestPriceExecute(r ApiRequestPriceRequest) (interface{}, *http.Response, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  interface{}
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "PricingAPIService.RequestPrice")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/request/price"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.country == nil {
		return localVarReturnValue, nil, reportError("country is required and must be specified")
	}
	if r.service == nil {
		return localVarReturnValue, nil, reportError("service is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/x-www-form-urlencoded"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	parameterAddToHeaderOrQuery(localVarFormParams, "country", r.country, "", "")
	parameterAddToHeaderOrQuery(localVarFormParams, "service", r.service, "", "")
	if r.pool != nil {
		parameterAddToHeaderOrQuery(localVarFormParams, "pool", r.pool, "", "")
	}
	if r.skipSuccessRate != nil {
		parameterAddToHeaderOrQuery(localVarFormParams, "skip_success_rate", r.skipSuccessRate, "", "")
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 {
			var v interface{}
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
					newErr.error = formatErrorMessage(localVarHTTPResponse.Status, &v)
					newErr.model = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

type ApiRequestPricingRequest struct {
	ctx context.Context
	ApiService PricingAPI
	country *string
	service *string
	pool *string
	maxPrice *float32
}

// Optional parameter to request services per country
func (r ApiRequestPricingRequest) Country(country string) ApiRequestPricingRequest {
	r.country = &country
	return r
}

// Service name or service ID which can be retrieved at the /service/retrieve_all endpoint
func (r ApiRequestPricingRequest) Service(service string) ApiRequestPricingRequest {
	r.service = &service
	return r
}

func (r ApiRequestPricingRequest) Pool(pool string) ApiRequestPricingRequest {
	r.pool = &pool
	return r
}

func (r ApiRequestPricingRequest) MaxPrice(maxPrice float32) ApiRequestPricingRequest {
	r.maxPrice = &maxPrice
	return r
}

func (r ApiRequestPricingRequest) Execute() (interface{}, *http.Response, error) {
	return r.ApiService.RequestPricingExecute(r)
}

/*
RequestPricing Retrieve all pricing

Retrieves prices, optionally filtered by country, service, pool and maximum price (`max_price` is rounded to two decimals).

Without any filter the response is the full catalog (about 20 MB), rebuilt once an hour. It is sent with `ETag`, `Last-Modified` and `Cache-Control` headers: send `If-None-Match` (or `If-Modified-Since`) with your next request and you get `304 Not Modified` with no body while the catalog has not changed.

 @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
 @return ApiRequestPricingRequest
*/
func (a *PricingAPIService) RequestPricing(ctx context.Context) ApiRequestPricingRequest {
	return ApiRequestPricingRequest{
		ApiService: a,
		ctx: ctx,
	}
}

// Execute executes the request
//  @return interface{}
func (a *PricingAPIService) RequestPricingExecute(r ApiRequestPricingRequest) (interface{}, *http.Response, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  interface{}
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "PricingAPIService.RequestPricing")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/request/pricing"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/x-www-form-urlencoded"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	if r.country != nil {
		parameterAddToHeaderOrQuery(localVarFormParams, "country", r.country, "", "")
	}
	if r.service != nil {
		parameterAddToHeaderOrQuery(localVarFormParams, "service", r.service, "", "")
	}
	if r.pool != nil {
		parameterAddToHeaderOrQuery(localVarFormParams, "pool", r.pool, "", "")
	}
	if r.maxPrice != nil {
		parameterAddToHeaderOrQuery(localVarFormParams, "max_price", r.maxPrice, "", "")
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: localVarHTTPResponse.Status,
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}
