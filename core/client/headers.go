package client

import (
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

func (c *Client) buildHeaders(headerOptions *HeaderOptions) (map[string]string, error) {
	date := time.Now()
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

	var err error
	if authMode == APIKeyAuthMode || authMode == OauthAuthMode {
		authHeader, err = c.config.AuthHeader(authMode, date)
		if err != nil {
			return nil, err
		}
	}

	headers = map[string]string{
		DateHeader:     date.Format(dateFormat),
		AuthHeader:     authHeader,
		"Content-Type": contentType,
	}
	return headers, nil
}
