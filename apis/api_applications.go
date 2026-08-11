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

// ApplicationsApi Applications service
type ApplicationsApi struct {
	Client *HttpClient
}

// DelegateUserLogin redirects a user to log into a third-party application.
func (a *ApplicationsApi) DelegateUserLogin(ctx context.Context, applicationId string, userId models.UserId) (*models.ApplicationDelegation, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    interface{}
		formFiles           []utilities.FormFile
		localVarReturnValue *models.ApplicationDelegation
	)

	localBasePath, err := a.Client.ClientConfiguration.ServerURLWithContext(ctx, "ApplicationsApi.DelegateUserLogin")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{message: err.Error()}
	}

	localVarPath := localBasePath + "/v1/applications/{applicationId}/users/{userId}/delegation"
	localVarPath = strings.Replace(localVarPath, "{"+"applicationId"+"}", url.PathEscape(parameterValueToString(applicationId, "applicationId")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"userId"+"}", url.PathEscape(parameterValueToString(userId, "userId")), -1)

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
