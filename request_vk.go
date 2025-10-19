package redsms

import (
	"errors"
	"net/http"
)

type VKParams struct {
	requireBaseParams

	From    string  `json:"from"`
	To      string  `json:"to"`
	Text    string  `json:"text"`
	Webhook *string `json:"dlrUrl,omitempty"`
}

func (p *VKParams) Validate() error {

	if p.From == "" {
		return errors.New("field 'From' is required")
	}

	if p.To == "" {
		return errors.New("field 'To' is required")
	}

	if p.Text == "" {
		return errors.New("field 'Text' is required")
	}

	return nil
}

func (p *VKParams) ValidateCascade() error {

	if p.From == "" {
		return errors.New("flied 'From' in 'VK' is required")
	}

	if p.To == "" {
		return errors.New("flied 'To' in 'VK' must not be filled in")
	}

	if p.Text == "" {
		return errors.New("flied 'Text' in 'VK' is required")
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'VK' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessageVK(params *VKParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("vk")

	resp, err := send[MessageResponse](s, http.MethodPost, sendMessageURL, params)
	if err != nil {
		return nil, err
	}

	return &Message{
		Item:    &resp.Items[0],
		Success: resp.Success,
	}, nil
}
