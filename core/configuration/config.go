package configuration

import (
	"time"
)

type Config interface {
	AuthHeader(authMode string, date time.Time) string
	IsOauthAuth() bool
	UrlPrefix() string
	GetRequestConfig() RequestConfig
}
