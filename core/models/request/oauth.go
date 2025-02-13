package core_request

type OAuthTokenRequest struct {
	GrantType    string
	ClientId     string
	ClientSecret string
}
