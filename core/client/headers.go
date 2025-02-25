package client

import (
	"fmt"
	"time"
)

const dateFormat = time.RFC1123

const (
	DateHeader = "Date"
	AuthHeader = "Authorization"

	OauthAuthMode  = "oauth"
	APIKeyAuthMode = "APIKey"
	NoAuthMode     = "None"

	JSONContentType           = "application/json"
	URLFormEncodedContentType = "application/x-www-form-urlencoded"
	PlainTextContentType      = "text/plain"
)

type HeaderOptions struct {
	AuthMode    string
	ContentType string
}

func (c *Client) buildHeaders(headerOptions *HeaderOptions) map[string]string {
	date := time.Now()
	fmt.Println("date", date.String())
	var headers map[string]string

	//default
	contentType := JSONContentType
	var authMode string
	if c.config.IsOauthAuth() {
		authMode = OauthAuthMode
	} else {
		authMode = APIKeyAuthMode
	}

	authHeader := ""

	if headerOptions != nil {

		if headerOptions.ContentType != "" {
			contentType = headerOptions.ContentType
		}
		if headerOptions.AuthMode != "" {
			authMode = headerOptions.AuthMode
		}
	}

	if authMode == APIKeyAuthMode || authMode == OauthAuthMode {
		authHeader = c.config.AuthHeader(authMode, date)
	}

	headers = map[string]string{
		DateHeader:     date.Format(dateFormat),
		AuthHeader:     authHeader,
		"Content-Type": contentType,
	}
	return headers
}
