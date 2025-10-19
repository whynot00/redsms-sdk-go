package redsms

import (
	"fmt"
	"net/url"
)

func Int(v int) *int { return &v }

func Int64(v int64) *int64 { return &v }

func String(v string) *string { return &v }

func isValidURL(s string) bool {
	if s == "" {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && u.Scheme != "" && u.Host != ""
}

func createInfoURL(uuid string) string {

	return fmt.Sprintf("%s/%s", sendMessageURL, uuid)
}
