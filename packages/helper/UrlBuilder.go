package helper

import "fmt"

func UrlBuilder(serverName, path string) string {
	return fmt.Sprintf("https://%s/%s", serverName, path)
}
