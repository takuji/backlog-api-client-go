package backlog

import (
	"context"
	"net/http"
	"net/url"
)

// OAuth2Credentials identifies a registered Backlog OAuth 2.0 application.
type OAuth2Credentials struct {
	ClientID     string
	ClientSecret string
}

// OAuth2 handles authorization and token requests for a Backlog space.
type OAuth2 struct {
	client      *Client
	credentials OAuth2Credentials
}

// NewOAuth2 configures OAuth 2.0 for one space.
func NewOAuth2(config Config, credentials OAuth2Credentials) (*OAuth2, error) {
	config.APIKey, config.AccessToken = "", ""
	client, err := NewClient(config)
	if err != nil {
		return nil, err
	}
	return &OAuth2{client: client, credentials: credentials}, nil
}

// GetAuthorizationURL builds the URL to which the user is sent to authorize access.
func (o *OAuth2) GetAuthorizationURL(redirectURI, state string) string {
	query := url.Values{"client_id": {o.credentials.ClientID}, "response_type": {"code"}}
	if redirectURI != "" {
		query.Set("redirect_uri", redirectURI)
	}
	if state != "" {
		query.Set("state", state)
	}
	return o.client.WebAppBaseURL() + "/OAuth2AccessRequest.action?" + query.Encode()
}

// GetAccessToken exchanges an authorization code for tokens.
func (o *OAuth2) GetAccessToken(ctx context.Context, code, redirectURI string) (AccessToken, error) {
	params := Params{"grant_type": "authorization_code", "code": code}
	if redirectURI != "" {
		params["redirect_uri"] = redirectURI
	}
	return o.exchange(ctx, params)
}

// RefreshAccessToken exchanges a refresh token for a new access token.
func (o *OAuth2) RefreshAccessToken(ctx context.Context, refreshToken string) (AccessToken, error) {
	return o.exchange(ctx, Params{"grant_type": "refresh_token", "refresh_token": refreshToken})
}

func (o *OAuth2) exchange(ctx context.Context, params Params) (AccessToken, error) {
	params["client_id"] = o.credentials.ClientID
	params["client_secret"] = o.credentials.ClientSecret
	return requestJSON[AccessToken](ctx, o.client, http.MethodPost, apiPath("oauth2/token"), params)
}
