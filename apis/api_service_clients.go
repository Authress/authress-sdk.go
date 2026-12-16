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

// ServiceClientsApi ServiceClients service
type ServiceClientsApi struct {
	Client *HttpClient
}

// CreateClient creates a service client.
func (a *ServiceClientsApi) CreateClient(ctx context.Context, client *models.Client) (*models.Client, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.Client
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "ServiceClientsApi.CreateClient")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/clients"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if client == nil {
		return localVarReturnValue, nil, reportError("client is required and must be specified")
	}

	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/links+json"
	localVarPostBody = client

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

// GetClient retrieves a service client by ID.
func (a *ServiceClientsApi) GetClient(ctx context.Context, clientId string) (*models.Client, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.Client
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "ServiceClientsApi.GetClient")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/clients/{clientId}"
	localVarPath = strings.Replace(localVarPath, "{"+"clientId"+"}", url.PathEscape(parameterValueToString(clientId, "clientId")), -1)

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

// GetClients returns a list of service clients.
func (a *ServiceClientsApi) GetClients(ctx context.Context) (*models.ClientCollection, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.ClientCollection
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "ServiceClientsApi.GetClients")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/clients"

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

// UpdateClient updates a service client.
func (a *ServiceClientsApi) UpdateClient(ctx context.Context, clientId string, client *models.Client) (*models.Client, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPut
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.Client
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "ServiceClientsApi.UpdateClient")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/clients/{clientId}"
	localVarPath = strings.Replace(localVarPath, "{"+"clientId"+"}", url.PathEscape(parameterValueToString(clientId, "clientId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if client == nil {
		return localVarReturnValue, nil, reportError("client is required and must be specified")
	}

	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/links+json"
	localVarPostBody = client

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

// DeleteClient deletes a service client.
func (a *ServiceClientsApi) DeleteClient(ctx context.Context, clientId string) (*http.Response, error) {
	var (
		localVarHTTPMethod = http.MethodDelete
		localVarPostBody   interface{}
		formFiles          []utilities.FormFile
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "ServiceClientsApi.DeleteClient")
	if err != nil {
		return nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/clients/{clientId}"
	localVarPath = strings.Replace(localVarPath, "{"+"clientId"+"}", url.PathEscape(parameterValueToString(clientId, "clientId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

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

// RequestAccessKey generates an access key for a service client.
func (a *ServiceClientsApi) RequestAccessKey(ctx context.Context, clientId string, body *models.ClientAccessKey) (*models.ClientAccessKey, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.ClientAccessKey
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "ServiceClientsApi.RequestAccessKey")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/clients/{clientId}/access-keys"
	localVarPath = strings.Replace(localVarPath, "{"+"clientId"+"}", url.PathEscape(parameterValueToString(clientId, "clientId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	localVarHeaderParams["Accept"] = "application/links+json"
	// The API rejects readOnly properties and unknown keys, so the request is narrower than the model that also serves responses.
	if requestBody := accessKeyRequestBody(body); requestBody != nil {
		localVarHeaderParams["Content-Type"] = "application/json"
		localVarPostBody = requestBody
	}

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

func accessKeyRequestBody(body *models.ClientAccessKey) map[string]interface{} {
	if body == nil {
		return nil
	}
	requestBody := map[string]interface{}{}
	if body.PublicKey.IsSet() {
		requestBody["publicKey"] = body.PublicKey.Get()
	}
	if body.Algorithm.IsSet() {
		requestBody["algorithm"] = body.Algorithm.Get()
	}
	if len(requestBody) == 0 {
		return nil
	}
	return requestBody
}

// DeleteAccessKey deletes an access key for a service client.
func (a *ServiceClientsApi) DeleteAccessKey(ctx context.Context, clientId string, keyId string) (*http.Response, error) {
	var (
		localVarHTTPMethod = http.MethodDelete
		localVarPostBody   interface{}
		formFiles          []utilities.FormFile
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "ServiceClientsApi.DeleteAccessKey")
	if err != nil {
		return nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/clients/{clientId}/access-keys/{keyId}"
	localVarPath = strings.Replace(localVarPath, "{"+"clientId"+"}", url.PathEscape(parameterValueToString(clientId, "clientId")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"keyId"+"}", url.PathEscape(parameterValueToString(keyId, "keyId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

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
