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

// InvitesApi Invites service
type InvitesApi struct {
	Client *HttpClient
}

// CreateInvite creates an invite to assign permissions to a user who hasn't logged in yet.
func (a *InvitesApi) CreateInvite(ctx context.Context, invite *models.Invite) (*models.Invite, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.Invite
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "InvitesApi.CreateInvite")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/invites"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if invite == nil {
		return localVarReturnValue, nil, reportError("invite is required and must be specified")
	}

	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/links+json"
	localVarPostBody = invite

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

// DeleteInvite deletes an invite.
func (a *InvitesApi) DeleteInvite(ctx context.Context, inviteId string) (*http.Response, error) {
	var (
		localVarHTTPMethod = http.MethodDelete
		localVarPostBody   interface{}
		formFiles          []utilities.FormFile
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "InvitesApi.DeleteInvite")
	if err != nil {
		return nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/invites/{inviteId}"
	localVarPath = strings.Replace(localVarPath, "{"+"inviteId"+"}", url.PathEscape(parameterValueToString(inviteId, "inviteId")), -1)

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

// GetInvite retrieves an invite by ID.
func (a *InvitesApi) GetInvite(ctx context.Context, inviteId string) (*models.Invite, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.Invite
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "InvitesApi.GetInvite")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/invites/{inviteId}"
	localVarPath = strings.Replace(localVarPath, "{"+"inviteId"+"}", url.PathEscape(parameterValueToString(inviteId, "inviteId")), -1)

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

// RespondToInvite accepts an invite, granting the user the associated permissions.
func (a *InvitesApi) RespondToInvite(ctx context.Context, inviteId string) (*http.Response, error) {
	var (
		localVarHTTPMethod = http.MethodPatch
		localVarPostBody   interface{}
		formFiles          []utilities.FormFile
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "InvitesApi.RespondToInvite")
	if err != nil {
		return nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/invites/{inviteId}"
	localVarPath = strings.Replace(localVarPath, "{"+"inviteId"+"}", url.PathEscape(parameterValueToString(inviteId, "inviteId")), -1)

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
