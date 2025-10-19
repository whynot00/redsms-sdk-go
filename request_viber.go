package redsms

import (
	"errors"
	"net/http"
)

type ViberParams struct {
	requireBaseParams

	From       string  `json:"from"`
	To         string  `json:"to"`
	Text       string  `json:"text"`
	ImageURL   *string `json:"viber_imageUrl,omitempty"`
	ButtonText *string `json:"viber_btnText,omitempty"`
	ButtonURL  *string `json:"viber_btnUrl,omitempty"`
	Webhook    *string `json:"dlrUrl,omitempty"`
}

func (p *ViberParams) Validate() error {

	if p.From == "" {
		return errors.New("flied 'From' is required")
	}

	if p.To == "" {
		return errors.New("flied 'To' is required")
	}

	if p.Text == "" {
		return errors.New("flied 'Text' is required")
	}

	if p.ImageURL != nil && !isValidURL(*p.ImageURL) {
		return errors.New("field 'ImageURL' must contain a link to the image")
	}

	if p.ButtonURL != nil && !isValidURL(*p.ButtonURL) {
		return errors.New("field 'Button' must contain a link")
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' must contain a link")
	}

	return nil
}

func (p *ViberParams) ValidateCascade() error {

	if p.From == "" {
		return errors.New("flied 'From' in 'Viber' is required")
	}

	if p.To != "" {
		return errors.New("flied 'To' in 'Viber' must not be filled in")
	}

	if p.Text == "" {
		return errors.New("flied 'Text' in 'Viber' is required")
	}

	if p.ImageURL != nil && !isValidURL(*p.ImageURL) {
		return errors.New("field 'ImageURL' in 'Viber' must contain a link to the image")
	}

	if p.ButtonURL != nil && !isValidURL(*p.ButtonURL) {
		return errors.New("field 'Button' in 'Viber' must contain a link")
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'Viber' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessageViber(params *ViberParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("viber")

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
