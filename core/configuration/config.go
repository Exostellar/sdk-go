package configuration

import (
	"time"
)

type Config interface {
	AuthHeader(authMode string, date time.Time) string
	UrlPrefix() string
	GetRequestConfig() RequestConfig
}
