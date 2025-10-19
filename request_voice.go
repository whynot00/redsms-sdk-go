package redsms

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
)

var (
	enumVoiceType    = []string{"alyss", "erkanyavas", "ermil", "jane", "oksana", "omazh", "zahar"}
	enumVoiceEmotion = []string{"good", "neutral", "evil"}
)

type VoiceParams struct {
	requireBaseParams

	From         string   `json:"from"`
	To           string   `json:"to"`
	Text         string   `json:"text"`
	VoiceType    *string  `json:"voice_voice,omitempty"`
	VoiceSpeed   *float64 `json:"voice_speed,omitempty"`
	VoiceEmotion *string  `json:"voice_emotion,omitempty"`
	Webhook      *string  `json:"dlrUrl,omitempty"`
}

func (p *VoiceParams) Validate() error {

	if p.From == "" {
		return errors.New("field 'From' is required")
	}

	if p.To == "" {
		return errors.New("field 'To' is required")
	}

	if p.Text == "" {
		return errors.New("field 'Text' is required")
	}

	if p.VoiceType != nil && slices.Contains(enumVoiceType, *p.VoiceType) {
		return fmt.Errorf("field 'VoiceType' must be equal to one of the following: %s", enumVoiceType)
	}

	if p.VoiceSpeed != nil && (*p.VoiceSpeed < 0.1 || *p.VoiceSpeed > 2.0) {
		return errors.New("field 'VoiceSpeed' acceptable values are from 0.1 to 2")
	}

	if p.VoiceEmotion != nil && slices.Contains(enumVoiceEmotion, *p.VoiceEmotion) {
		return fmt.Errorf("field 'VoiceEmotion' must be equal to one of the following: %s", enumVoiceType)
	}

	if p.Webhook != nil && !isValidURL(*p.Webhook) {
		return errors.New("field 'Webhook' must be a link")
	}

	return nil
}

func (p *VoiceParams) ValidateCascade() error {

	if p.From == "" {
		return errors.New("field 'From' in 'Voice' is required")
	}

	if p.To != "" {
		return errors.New("flied 'To' in 'Voice' must not be filled in")
	}

	if p.Text == "" {
		return errors.New("field 'Text' in 'Voice' is required")
	}

	if p.VoiceType != nil && slices.Contains(enumVoiceType, *p.VoiceType) {
		return fmt.Errorf("field 'VoiceType' in 'Voice' must be equal to one of the following: %s", enumVoiceType)
	}

	if p.VoiceSpeed != nil && (*p.VoiceSpeed < 0.1 || *p.VoiceSpeed > 2.0) {
		return errors.New("field 'VoiceSpeed' in 'Voice' acceptable values are from 0.1 to 2")
	}

	if p.VoiceEmotion != nil && slices.Contains(enumVoiceEmotion, *p.VoiceEmotion) {
		return fmt.Errorf("field 'VoiceEmotion' in 'Voice' must be equal to one of the following: %s", enumVoiceType)
	}

	if p.Webhook != nil {
		return errors.New("field 'Webhook' in 'Voice' must not be filled in")
	}

	return nil
}

func (s *RedSMS) MessageVoice(params *VoiceParams) (*Message, error) {

	params.withDebug(s.debug)
	params.withRoute("voice")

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
