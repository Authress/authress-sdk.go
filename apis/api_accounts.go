package apis

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/authress/authress-sdk.go/models"
	"github.com/authress/authress-sdk.go/utilities"
)

// AccountsApi Accounts service
type AccountsApi struct {
	Client *HttpClient
}

// DelegateAuthentication links an external provider identity.
func (a *AccountsApi) DelegateAuthentication(ctx context.Context, identityRequest *models.IdentityRequest) (*http.Response, error) {
	var (
		localVarHTTPMethod = http.MethodPost
		localVarPostBody   interface{}
		formFiles          []utilities.FormFile
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "AccountsApi.DelegateAuthentication")
	if err != nil {
		return nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/identities"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if identityRequest == nil {
		return nil, reportError("identityRequest is required and must be specified")
	}

	localVarHeaderParams["Content-Type"] = "application/json"
	localVarPostBody = identityRequest

	req, err := a.Client.prepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return nil, err
	}

	localVarHTTPResponse, err := a.Client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 400 && localVarHTTPResponse.StatusCode < 500 {
		return localVarHTTPResponse, &ClientHttpError{GenericOpenAPIError{statusCode: localVarHTTPResponse.StatusCode, body: localVarBody, message: fmt.Sprintf("Authress API: %s", localVarHTTPResponse.Status)}}
	}
	if localVarHTTPResponse.StatusCode >= 500 {
		return localVarHTTPResponse, &ServerHttpError{GenericOpenAPIError{statusCode: localVarHTTPResponse.StatusCode, body: localVarBody, message: fmt.Sprintf("Authress API: %s", localVarHTTPResponse.Status)}}
	}

	return localVarHTTPResponse, nil
}

// GetAccount retrieves account information.
func (a *AccountsApi) GetAccount(ctx context.Context, accountId string) (*models.Account, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.Account
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "AccountsApi.GetAccount")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/accounts/{accountId}"
	localVarPath = strings.Replace(localVarPath, "{"+"accountId"+"}", url.PathEscape(parameterValueToString(accountId, "accountId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	localVarHeaderParams["Accept"] = "application/links+json"

	req, err := a.Client.prepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 400 && localVarHTTPResponse.StatusCode < 500 {
		return localVarReturnValue, localVarHTTPResponse, &ClientHttpError{GenericOpenAPIError{statusCode: localVarHTTPResponse.StatusCode, body: localVarBody, message: fmt.Sprintf("Authress API: %s", localVarHTTPResponse.Status)}}
	}
	if localVarHTTPResponse.StatusCode >= 500 {
		return localVarReturnValue, localVarHTTPResponse, &ServerHttpError{GenericOpenAPIError{statusCode: localVarHTTPResponse.StatusCode, body: localVarBody, message: fmt.Sprintf("Authress API: %s", localVarHTTPResponse.Status)}}
	}

	err = a.Client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &GenericOpenAPIError{body: localVarBody, message: err.Error()}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetAccountIdentities returns a list of linked external provider identities.
func (a *AccountsApi) GetAccountIdentities(ctx context.Context) (*models.IdentityCollection, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.IdentityCollection
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "AccountsApi.GetAccountIdentities")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/identities"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	localVarHeaderParams["Accept"] = "application/links+json"

	req, err := a.Client.prepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 400 && localVarHTTPResponse.StatusCode < 500 {
		return localVarReturnValue, localVarHTTPResponse, &ClientHttpError{GenericOpenAPIError{statusCode: localVarHTTPResponse.StatusCode, body: localVarBody, message: fmt.Sprintf("Authress API: %s", localVarHTTPResponse.Status)}}
	}
	if localVarHTTPResponse.StatusCode >= 500 {
		return localVarReturnValue, localVarHTTPResponse, &ServerHttpError{GenericOpenAPIError{statusCode: localVarHTTPResponse.StatusCode, body: localVarBody, message: fmt.Sprintf("Authress API: %s", localVarHTTPResponse.Status)}}
	}

	err = a.Client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &GenericOpenAPIError{body: localVarBody, message: err.Error()}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetAccounts returns a list of accounts the user has access to.
func (a *AccountsApi) GetAccounts(ctx context.Context) (*models.AccountCollection, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.AccountCollection
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "AccountsApi.GetAccounts")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/accounts"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	localVarHeaderParams["Accept"] = "application/links+json"

	req, err := a.Client.prepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 400 && localVarHTTPResponse.StatusCode < 500 {
		return localVarReturnValue, localVarHTTPResponse, &ClientHttpError{GenericOpenAPIError{statusCode: localVarHTTPResponse.StatusCode, body: localVarBody, message: fmt.Sprintf("Authress API: %s", localVarHTTPResponse.Status)}}
	}
	if localVarHTTPResponse.StatusCode >= 500 {
		return localVarReturnValue, localVarHTTPResponse, &ServerHttpError{GenericOpenAPIError{statusCode: localVarHTTPResponse.StatusCode, body: localVarBody, message: fmt.Sprintf("Authress API: %s", localVarHTTPResponse.Status)}}
	}

	err = a.Client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &GenericOpenAPIError{body: localVarBody, message: err.Error()}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}
