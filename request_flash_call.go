package redsms

import (
	"errors"
	"net/http"
)

type FlashCallParams struct {
	requireBaseParams

	To      string  `json:"to"`
	Text    string  `json:"text"`
	Webhook *string `json:"dlrUrl,omitempty"`
}

func (p *FlashCallParams) Validate() error {

	if p.To == "" {
		return errors.New("field 'To' is required")
	}

	if p.Text == "" {
		return errors.New("field 'Text' is required")
	}

	if p.Webhook != nil && !isValidURL(*p.Webhook) {
		return errors.New("field 'Webhook' must be a link")
	}

	return nil
}

func (p *FlashCallParams) ValidateCascade() error {

	if p.To != "" {
		return errors.New("field 'To' in 'FlashCall' must not be filled in")
	}

	if p.Text == "" {
		return errors.New("field 'Text' in 'FlashCall' is required")
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'FlashCall' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessageFlashCall(params *FlashCallParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("fcall")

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
