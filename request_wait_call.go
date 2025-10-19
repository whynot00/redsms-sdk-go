package redsms

import (
	"errors"
	"net/http"
)

type WaitCallParams struct {
	requireBaseParams

	To       string  `json:"to"`
	Text     *string `json:"text,omitempty"`
	Validity *int    `json:"validity,omitempty"`
	Webhook  *string `json:"dlrUrl,omitempty"`
}

func (p *WaitCallParams) Validate() error {

	if p.To == "" {
		return errors.New("field 'To' is required")
	}

	if p.Text != nil && *p.Text == "" {
		return errors.New("field 'Text' should not be empty")
	}

	if p.Validity != nil && (*p.Validity < 60 || *p.Validity > 600) {
		return errors.New("field 'Validity' should be at least 60 and no more than 600")
	}

	if p.Webhook != nil && !isValidURL(*p.Webhook) {
		return errors.New("field 'Webhook' must be a link")
	}

	return nil
}

func (p *WaitCallParams) ValidateCascade() error {

	if p.To == "" {
		return errors.New("flied 'To' in 'WaitCall' must not be filled in")
	}

	if p.Text != nil && *p.Text == "" {
		return errors.New("field 'Text' in 'WaitCall' should not be empty")
	}

	if p.Validity != nil && (*p.Validity < 60 || *p.Validity > 600) {
		return errors.New("field 'Validity' in 'WaitCall' should be at least 60 and no more than 600")
	}

	if p.Webhook != nil && !isValidURL(*p.Webhook) {
		return errors.New("field 'Webhook' in 'WaitCall' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessageWaitCall(params *WaitCallParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("wcall")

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
