package redsms

import (
	"errors"
	"net/http"
)

type HLRParams struct {
	requireBaseParams

	To       string  `json:"to"`
	Validity *int    `json:"validity,omitempty"`
	Webhook  *string `json:"dlrUrl,omitempty"`
}

func (p *HLRParams) Validate() error {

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

func (p *HLRParams) ValidateCascade() error {

	if p.To != "" {
		return errors.New("field 'To' in 'HLR' must not be filled in")
	}

	if p.Validity != nil && (*p.Validity < 60 || *p.Validity > 86400) {
		return errors.New("field 'Validity' in 'HLR' should be at least 60 and no more than 86400")
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'HLR' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessageHLR(params *HLRParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("hlr")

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
