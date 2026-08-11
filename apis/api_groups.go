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

// GroupsApi Groups service
type GroupsApi struct {
Client *HttpClient
}

// CreateGroup creates a group.
func (a *GroupsApi) CreateGroup(ctx context.Context, group *models.Group) (*models.Group, *http.Response, error) {
var (
localVarHTTPMethod  = http.MethodPost
localVarPostBody    interface{}
formFiles           []utilities.FormFile
localVarReturnValue *models.Group
)

localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "GroupsApi.CreateGroup")
if err != nil {
return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
}

localVarPath := localBasePath + "/v1/groups"

localVarHeaderParams := make(map[string]string)
localVarQueryParams := url.Values{}
localVarFormParams := url.Values{}
if group == nil {
return localVarReturnValue, nil, reportError("group is required and must be specified")
}

localVarHeaderParams["Content-Type"] = "application/json"
localVarHeaderParams["Accept"] = "application/links+json"
localVarPostBody = group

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

// DeleteGroup deletes a group.
func (a *GroupsApi) DeleteGroup(ctx context.Context, groupId models.GroupId) (*http.Response, error) {
var (
localVarHTTPMethod = http.MethodDelete
localVarPostBody   interface{}
formFiles          []utilities.FormFile
)

localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "GroupsApi.DeleteGroup")
if err != nil {
return nil, &GenericOpenAPIError{message: err.Error()}
}

localVarPath := localBasePath + "/v1/groups/{groupId}"
localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(parameterValueToString(groupId, "groupId")), -1)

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

// GetGroup retrieves a group by ID.
func (a *GroupsApi) GetGroup(ctx context.Context, groupId models.GroupId) (*models.Group, *http.Response, error) {
var (
localVarHTTPMethod  = http.MethodGet
localVarPostBody    interface{}
formFiles           []utilities.FormFile
localVarReturnValue *models.Group
)

localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "GroupsApi.GetGroup")
if err != nil {
return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
}

localVarPath := localBasePath + "/v1/groups/{groupId}"
localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(parameterValueToString(groupId, "groupId")), -1)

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

// GetGroups returns a paginated list of groups.
func (a *GroupsApi) GetGroups(ctx context.Context) (*models.GroupCollection, *http.Response, error) {
var (
localVarHTTPMethod  = http.MethodGet
localVarPostBody    interface{}
formFiles           []utilities.FormFile
localVarReturnValue *models.GroupCollection
)

localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "GroupsApi.GetGroups")
if err != nil {
return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
}

localVarPath := localBasePath + "/v1/groups"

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

// UpdateGroup updates a group.
func (a *GroupsApi) UpdateGroup(ctx context.Context, groupId models.GroupId, group *models.Group) (*models.Group, *http.Response, error) {
var (
localVarHTTPMethod  = http.MethodPut
localVarPostBody    interface{}
formFiles           []utilities.FormFile
localVarReturnValue *models.Group
)

localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "GroupsApi.UpdateGroup")
if err != nil {
return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
}

localVarPath := localBasePath + "/v1/groups/{groupId}"
localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(parameterValueToString(groupId, "groupId")), -1)

localVarHeaderParams := make(map[string]string)
localVarQueryParams := url.Values{}
localVarFormParams := url.Values{}
if group == nil {
return localVarReturnValue, nil, reportError("group is required and must be specified")
}

localVarHeaderParams["Content-Type"] = "application/json"
localVarHeaderParams["Accept"] = "application/links+json"
localVarPostBody = group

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
