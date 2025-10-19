package redsms

import (
	"net/http"
)

func (s *RedSMS) ClientInfo() (*ProfileInfo, error) {

	return send[ProfileInfo](s, http.MethodGet, clinetInfoURL, nil)
}
