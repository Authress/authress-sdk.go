package authress

import (
	"net/http"

	"github.com/authress/authress-sdk.go/apis"
)

// Authress manages communication with the Authress API vv1
// In most cases there should be only one, shared, Authress.
type AuthressClient struct {
	authressSettings 	*AuthressSettings

	// API Services
	AccessRecords       *apis.AccessRecordsApi
	Accounts            *apis.AccountsApi
	Applications        *apis.ApplicationsApi
	Connections         *apis.ConnectionsApi
	Extensions          *apis.ExtensionsApi
	Groups              *apis.GroupsApi
	Invites             *apis.InvitesApi
	ResourcePermissions *apis.ResourcePermissionsApi
	Roles               *apis.RolesApi
	ServiceClients      *apis.ServiceClientsApi
	Tenants             *apis.TenantsApi
	UserPermissions     *apis.UserPermissionsApi
	Users               *apis.UsersApi
}

// New creates a new Authress API client.
func NewAuthressClient(authressSettings AuthressSettings) *AuthressClient {
	httpClient := apis.HttpClient{
		InternalClient: http.DefaultClient,
		ClientConfiguration: &apis.Configuration{
			Version:   		GetBuildInfo().Version,
			UserAgent: 		authressSettings.UserAgent,
			Scheme:    		authressSettings.AuthressApiUrl.Scheme,
			Host:      		authressSettings.AuthressApiUrl.Host,
			DefaultHeader:	map[string]string{
				"Authorization":  ("Bearer " + authressSettings.ServiceClientAccessKey),
			},
		},
	}

	authressClient := AuthressClient{
		AccessRecords:		 &apis.AccessRecordsApi{ Client: &httpClient},
		Accounts:            &apis.AccountsApi{Client: &httpClient},
		Applications:        &apis.ApplicationsApi{Client: &httpClient},
		Connections:         &apis.ConnectionsApi{Client: &httpClient},
		Extensions:          &apis.ExtensionsApi{Client: &httpClient},
		Groups:              &apis.GroupsApi{Client: &httpClient},
		Invites:             &apis.InvitesApi{Client: &httpClient},
		ResourcePermissions: &apis.ResourcePermissionsApi{Client: &httpClient},
		Roles:               &apis.RolesApi{Client: &httpClient},
		ServiceClients:      &apis.ServiceClientsApi{Client: &httpClient},
		Tenants:             &apis.TenantsApi{Client: &httpClient},
		UserPermissions:     &apis.UserPermissionsApi{Client: &httpClient},
		Users:               &apis.UsersApi{Client: &httpClient},
	}

	return &authressClient
}
