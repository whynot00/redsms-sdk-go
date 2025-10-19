package redsms

import (
	"errors"
	"net/http"
	"time"
)

type SMSParams struct {
	requireBaseParams

	From      string  `json:"from"`
	To        string  `json:"to"`
	Text      string  `json:"text"`
	Validity  *int    `json:"validity,omitempty"`
	StartTime *int64  `json:"startTime,omitempty"` // UNIX time
	Webhook   *string `json:"dlrUrl,omitempty"`
}

func (p *SMSParams) Validate() error {

	if p.StartTime != nil && (*p.StartTime < time.Now().Unix() || *p.StartTime > maxScheduleWindow) {
		return errors.New("the field 'StartTime' should not be less than the current time and should not be more than now + 7 days")
	}

	if p.From == "" {
		return errors.New("field 'From' is required")
	}

	if p.To == "" {
		return errors.New("field 'To' is required")
	}

	if p.Text == "" {
		return errors.New("field 'Text' is required")
	}

	if p.Validity != nil && (*p.Validity < 600 || *p.Validity > 86400) {
		return errors.New("field 'StartTime' should be no earlier than now and no later than 7 days ahead")
	}

	return nil
}

func (p *SMSParams) ValidateCascade() error {

	if p.StartTime != nil {
		return errors.New("the field 'StartTime' in 'SMS' must not be filled in")
	}

	if p.To != "" {
		return errors.New("field 'To' in 'SMS' must not be filled in")
	}

	if p.From == "" {
		return errors.New("field 'From' in 'SMS' is required")
	}

	if p.Text == "" {
		return errors.New("field 'Text' in 'SMS' is required")
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'SMS' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessageSMS(params *SMSParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("sms")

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
