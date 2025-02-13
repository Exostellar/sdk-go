package core_response

type OauthUrlResponse struct {
	Url       string
	LoginType string
}

type OauthTokenResponse struct {
	AccessToken      string
	TokenType        string
	Scope            string
	ExpiresIn        int
	RefreshExpiresIn int
	NotBeforePolicy  int
}
