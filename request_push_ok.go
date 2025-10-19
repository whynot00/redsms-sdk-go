package redsms

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
)

var (
	enumPushOkText = []string{"enter", "reg", "phone"}
)

type PushOKParams struct {
	requireBaseParams

	To      string  `json:"to"`
	Text    *string `json:"text,omitempty"`
	Webhook *string `json:"dlrUrl,omitempty"`
}

func (p *PushOKParams) Validate() error {

	if p.To == "" {
		return errors.New("field 'To' is required")
	}

	if p.Text != nil && slices.Contains(enumPushOkText, *p.Text) {
		return fmt.Errorf("field 'Text' must be equal to one of the following: %s", enumPushOkText)
	}

	if p.Webhook != nil && !isValidURL(*p.Webhook) {
		return errors.New("field 'Webhook' must be a link")
	}

	return nil
}

func (p *PushOKParams) ValidateCascade() error {

	if p.To != "" {
		return errors.New("field 'To' in 'HLR' must not be filled in")
	}

	if p.Text != nil && slices.Contains(enumPushOkText, *p.Text) {
		return fmt.Errorf("field 'Text' in 'PushOK' must be equal to one of the following: %s", enumPushOkText)
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'HLR' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessagePushOK(params *PushOKParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("pushok")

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
