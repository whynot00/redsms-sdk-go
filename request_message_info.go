package redsms

import (
	"net/http"
)

func (s *RedSMS) MessageInfo(uuid string) (*Message, error) {

	return send[Message](s, http.MethodGet, createInfoURL(uuid), nil)
}
