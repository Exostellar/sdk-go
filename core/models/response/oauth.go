package core_response

type OauthUrlResponse struct {
	Url       string `json:"url"`
	LoginType string `json:"login_type"`
}

type OauthTokenResponse struct {
	AccessToken      string
	TokenType        string
	Scope            string
	ExpiresIn        int
	RefreshExpiresIn int
	NotBeforePolicy  int
}
