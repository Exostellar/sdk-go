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
	authMode := APIKeyAuthMode

	if headerOptions != nil {
		if headerOptions.ContentType != "" {
			contentType = headerOptions.ContentType
		}
		if headerOptions.AuthMode != "" {
			authMode = headerOptions.AuthMode
		}

		if headerOptions.AuthMode != "" && headerOptions.AuthMode != NoAuthMode {
			authMode = c.config.AuthHeader(headerOptions.AuthMode, date)
		}
	}

	headers = map[string]string{
		DateHeader:     date.Format(dateFormat),
		AuthHeader:     authMode,
		"Content-Type": contentType,
	}
	return headers
}
