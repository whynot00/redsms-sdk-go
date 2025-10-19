package redsms

import (
	"errors"
	"net/http"
	"regexp"
)

type TelegramParams struct {
	requireBaseParams

	To      string  `json:"to"`
	Text    string  `json:"text"`
	Webhook *string `json:"dlrUrl,omitempty"`
}

func (p *TelegramParams) Validate() error {

	if p.To == "" {
		return errors.New("flied 'To' is required")
	}

	if p.Text == "" {
		return errors.New("field 'Text' is required")
	}

	var codeRegexp = regexp.MustCompile(`^\d{4,8}$`)
	if !codeRegexp.MatchString(p.Text) {
		return errors.New("field 'Text' must contain only numbers and be between 4 and 8 characters long")
	}

	return nil
}

func (p *TelegramParams) ValidateCascade() error {

	if p.To != "" {
		return errors.New("field 'To' in 'Telegram' must not be filled in")
	}

	if p.Text == "" {
		return errors.New("field 'Text' in 'Telegram' is required")
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'Telegram' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessageTelegram(params *TelegramParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("tgauth")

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
