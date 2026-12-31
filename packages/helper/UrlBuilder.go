package helper

import (
	"net/url"
)

func UrlBuilder(serverName, path string) *url.URL {
	return &url.URL{
		Scheme: "https",
		Host:   serverName,
		Path:   path,
	}
}
