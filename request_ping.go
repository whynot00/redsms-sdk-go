package redsms

import (
	"errors"
	"net/http"
)

type PingParams struct {
	requireBaseParams

	To       string  `json:"to"`
	Validity *int    `json:"validity,omitempty"`
	Webhook  *string `json:"dlrUrl,omitempty"`
}

func (p *PingParams) Validate() error {

	if p.To == "" {
		return errors.New("field 'To' is required")
	}

	if p.Validity != nil && (*p.Validity < 60 || *p.Validity > 86400) {
		return errors.New("field 'Validity' should be at least 60 and no more than 86400")
	}

	if p.Webhook != nil && !isValidURL(*p.Webhook) {
		return errors.New("field 'Webhook' must be a link")
	}

	return nil
}

func (p *PingParams) ValidateCascade() error {

	if p.To != "" {
		return errors.New("field 'To' in 'Ping' must not be filled in")
	}

	if p.Validity != nil && (*p.Validity < 60 || *p.Validity > 86400) {
		return errors.New("field 'Validity' in 'Ping' should be at least 60 and no more than 86400")
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'Ping' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessagePing(params *PingParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("ping")

	if err := params.Validate(); err != nil {
		return nil, err
	}

	resp, err := send[MessageResponse](s, http.MethodPost, sendMessageURL, params)
	if err != nil {
		return nil, err
	}

	return &Message{
		Item:    &resp.Items[0],
		Success: resp.Success,
	}, nil
}
