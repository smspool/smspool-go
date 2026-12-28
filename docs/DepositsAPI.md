# \DepositsAPI

All URIs are relative to *https://api.smspool.net*

Method | HTTP request | Description
------------- | ------------- | -------------
[**RequestAddress**](DepositsAPI.md#RequestAddress) | **Post** /request/address | Deposit address
[**RequestPaymentMethods**](DepositsAPI.md#RequestPaymentMethods) | **Get** /request/payment_methods | Deposit methods



## RequestAddress

> interface{} RequestAddress(ctx).Method(method).Execute()

Deposit address



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/smspool/smspool-go"
)

func main() {
	method := "method_example" // string | The deposit method: a `name` from `/request/payment_methods`, such as `BTC` or `USDT.TRON`

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DepositsAPI.RequestAddress(context.Background()).Method(method).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DepositsAPI.RequestAddress``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RequestAddress`: interface{}
	fmt.Fprintf(os.Stdout, "Response from `DepositsAPI.RequestAddress`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRequestAddressRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **method** | **string** | The deposit method: a &#x60;name&#x60; from &#x60;/request/payment_methods&#x60;, such as &#x60;BTC&#x60; or &#x60;USDT.TRON&#x60; | 

### Return type

**interface{}**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/x-www-form-urlencoded
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RequestPaymentMethods

> interface{} RequestPaymentMethods(ctx).Execute()

Deposit methods



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/smspool/smspool-go"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DepositsAPI.RequestPaymentMethods(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DepositsAPI.RequestPaymentMethods``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RequestPaymentMethods`: interface{}
	fmt.Fprintf(os.Stdout, "Response from `DepositsAPI.RequestPaymentMethods`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiRequestPaymentMethodsRequest struct via the builder pattern


### Return type

**interface{}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

