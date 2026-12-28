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


type DepositsAPI interface {

	/*
	RequestAddress Deposit address

	Returns your deposit address for a cryptocurrency, and creates it on the first call. What you send to the address is added to your balance once the payment confirms, less the method's fee.

You have one address per method. Later calls return the same address, so you can store it and reuse it for every deposit. An address can be replaced, for example by you on the [deposit page](https://www.smspool.net/balance/deposit); the address it replaced still credits your balance.

Send only the method's coin, on the method's network. Any other coin or network sent to the address is permanently lost.

An extra API key needs Full access for this endpoint. A Read only or Orders key is refused with `API_KEY_SCOPE`.

### Response

- `success`: `1` when an address is returned.
- `address`: the address to send to.
- `minimum_deposit`: the smallest deposit in USD; `0` means there is none. A smaller payment is not credited.
- `minimum_coin`, `minimum_ticker` and `minimum_label`: on some methods only. The minimum in the coin (`null` while the exchange rate is unknown), the coin's ticker, and the minimum as text. On these methods a smaller payment waits at the payment processor until you send the rest.
- `fee_percent` and `fee_fixed`: the fee taken from each deposit, as a percentage of the amount plus a fixed amount in USD.
- `fee_label`: the fee as text; empty when there is no fee.
- `fee_live`: `true` when `fee_fixed` is an estimate of the network's current cost. The fee is then worked out again when your payment is credited and can be a little higher or lower.

### When there is no address

These all answer with HTTP 200, so check for `address`:

- A method that is paid through a hosted checkout page has no address. The response has no `success` or `address`; it has a field named `create_..._form` set to `1`, and the fee fields. Deposit with such a method on the website.
- `success: 0` with `Invalid payment method`: `method` is not the name of an active deposit method.
- `success: 0` with `Failed to generate your address, please try again later!`: the payment processor did not issue an address. Try again later, or use another method.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiRequestAddressRequest
	*/
	RequestAddress(ctx context.Context) ApiRequestAddressRequest

	// RequestAddressExecute executes the request
	//  @return interface{}
	RequestAddressExecute(r ApiRequestAddressRequest) (interface{}, *http.Response, error)

	/*
	RequestPaymentMethods Deposit methods

	Lists the cryptocurrencies you can deposit with, one entry per coin and network. It needs no API key.

Pass an entry's `name` as `method` to `/request/address` to get your deposit address for it.

### Response

A JSON array. Each entry has:

- `name`: the method's identifier. A coin that runs on several networks has one entry per network, named `COIN.NETWORK` (`USDT.TRON`).
- `display_name`: the name shown on the website.
- `category_name`: the group the method is listed under.
- `minimum_deposit`: the smallest deposit in USD; `0` means there is none.
- `fee_percent` and `fee_fixed`: the fee taken from a deposit, as a percentage of the amount plus a fixed amount in USD.

The other fields are for internal use and can change without notice.

For some methods the minimum and the fixed fee follow the network's current cost. `/request/address` returns the figures that apply at that moment, so use those when they differ from this list.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiRequestPaymentMethodsRequest
	*/
	RequestPaymentMethods(ctx context.Context) ApiRequestPaymentMethodsRequest

	// RequestPaymentMethodsExecute executes the request
	//  @return interface{}
	RequestPaymentMethodsExecute(r ApiRequestPaymentMethodsRequest) (interface{}, *http.Response, error)
}

// DepositsAPIService DepositsAPI service
type DepositsAPIService service

type ApiRequestAddressRequest struct {
	ctx context.Context
	ApiService DepositsAPI
	method *string
}

// The deposit method: a &#x60;name&#x60; from &#x60;/request/payment_methods&#x60;, such as &#x60;BTC&#x60; or &#x60;USDT.TRON&#x60;
func (r ApiRequestAddressRequest) Method(method string) ApiRequestAddressRequest {
	r.method = &method
	return r
}

func (r ApiRequestAddressRequest) Execute() (interface{}, *http.Response, error) {
	return r.ApiService.RequestAddressExecute(r)
}

/*
RequestAddress Deposit address

Returns your deposit address for a cryptocurrency, and creates it on the first call. What you send to the address is added to your balance once the payment confirms, less the method's fee.

You have one address per method. Later calls return the same address, so you can store it and reuse it for every deposit. An address can be replaced, for example by you on the [deposit page](https://www.smspool.net/balance/deposit); the address it replaced still credits your balance.

Send only the method's coin, on the method's network. Any other coin or network sent to the address is permanently lost.

An extra API key needs Full access for this endpoint. A Read only or Orders key is refused with `API_KEY_SCOPE`.

### Response

- `success`: `1` when an address is returned.
- `address`: the address to send to.
- `minimum_deposit`: the smallest deposit in USD; `0` means there is none. A smaller payment is not credited.
- `minimum_coin`, `minimum_ticker` and `minimum_label`: on some methods only. The minimum in the coin (`null` while the exchange rate is unknown), the coin's ticker, and the minimum as text. On these methods a smaller payment waits at the payment processor until you send the rest.
- `fee_percent` and `fee_fixed`: the fee taken from each deposit, as a percentage of the amount plus a fixed amount in USD.
- `fee_label`: the fee as text; empty when there is no fee.
- `fee_live`: `true` when `fee_fixed` is an estimate of the network's current cost. The fee is then worked out again when your payment is credited and can be a little higher or lower.

### When there is no address

These all answer with HTTP 200, so check for `address`:

- A method that is paid through a hosted checkout page has no address. The response has no `success` or `address`; it has a field named `create_..._form` set to `1`, and the fee fields. Deposit with such a method on the website.
- `success: 0` with `Invalid payment method`: `method` is not the name of an active deposit method.
- `success: 0` with `Failed to generate your address, please try again later!`: the payment processor did not issue an address. Try again later, or use another method.

 @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
 @return ApiRequestAddressRequest
*/
func (a *DepositsAPIService) RequestAddress(ctx context.Context) ApiRequestAddressRequest {
	return ApiRequestAddressRequest{
		ApiService: a,
		ctx: ctx,
	}
}

// Execute executes the request
//  @return interface{}
func (a *DepositsAPIService) RequestAddressExecute(r ApiRequestAddressRequest) (interface{}, *http.Response, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  interface{}
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "DepositsAPIService.RequestAddress")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/request/address"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.method == nil {
		return localVarReturnValue, nil, reportError("method is required and must be specified")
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
	parameterAddToHeaderOrQuery(localVarFormParams, "method", r.method, "", "")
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
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 401 {
			var v interface{}
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
					newErr.error = formatErrorMessage(localVarHTTPResponse.Status, &v)
					newErr.model = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 {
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

type ApiRequestPaymentMethodsRequest struct {
	ctx context.Context
	ApiService DepositsAPI
}

func (r ApiRequestPaymentMethodsRequest) Execute() (interface{}, *http.Response, error) {
	return r.ApiService.RequestPaymentMethodsExecute(r)
}

/*
RequestPaymentMethods Deposit methods

Lists the cryptocurrencies you can deposit with, one entry per coin and network. It needs no API key.

Pass an entry's `name` as `method` to `/request/address` to get your deposit address for it.

### Response

A JSON array. Each entry has:

- `name`: the method's identifier. A coin that runs on several networks has one entry per network, named `COIN.NETWORK` (`USDT.TRON`).
- `display_name`: the name shown on the website.
- `category_name`: the group the method is listed under.
- `minimum_deposit`: the smallest deposit in USD; `0` means there is none.
- `fee_percent` and `fee_fixed`: the fee taken from a deposit, as a percentage of the amount plus a fixed amount in USD.

The other fields are for internal use and can change without notice.

For some methods the minimum and the fixed fee follow the network's current cost. `/request/address` returns the figures that apply at that moment, so use those when they differ from this list.

 @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
 @return ApiRequestPaymentMethodsRequest
*/
func (a *DepositsAPIService) RequestPaymentMethods(ctx context.Context) ApiRequestPaymentMethodsRequest {
	return ApiRequestPaymentMethodsRequest{
		ApiService: a,
		ctx: ctx,
	}
}

// Execute executes the request
//  @return interface{}
func (a *DepositsAPIService) RequestPaymentMethodsExecute(r ApiRequestPaymentMethodsRequest) (interface{}, *http.Response, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  interface{}
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "DepositsAPIService.RequestPaymentMethods")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/request/payment_methods"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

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
