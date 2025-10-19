package redsms

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type cascadeParams struct {
	requireBaseParams

	To string `json:"to"`

	routeRaw []string `json:"-"`

	// SMS
	SMSFrom     *string `json:"sms_from,omitempty"`
	SMSText     *string `json:"sms_text,omitempty"`
	SMSValidity *int    `json:"sms_validity,omitempty"`

	// Telegram
	TelegramText *string `json:"tgauth_text,omitempty"`

	// VK
	VKFrom *string `json:"vk_from,omitempty"`
	VKText *string `json:"vk_text,omitempty"`

	// Viber
	ViberFrom       *string `json:"viber_from,omitempty"`
	ViberText       *string `json:"viber_text,omitempty"`
	ViberImageURL   *string `json:"viber_imageUrl,omitempty"`
	ViberButtonText *string `json:"viber_btnText,omitempty"`
	ViberButtonURL  *string `json:"viber_btnUrl,omitempty"`

	// WaitCall
	WaitCallText     *string `json:"wcall_text,omitempty"`
	WaitCallValidity *int    `json:"wcall_validity,omitempty"`

	// FlashCall
	FlashCallText *string `json:"fcall_text,omitempty"`

	// Voice
	VoiceFrom         *string  `json:"voice_from,omitempty"`
	VoiceText         *string  `json:"voice_text,omitempty"`
	VoiceVoiceType    *string  `json:"voice_voice,omitempty"`
	VoiceVoiceSpeed   *float64 `json:"voice_speed,omitempty"`
	VoiceVoiceEmotion *string  `json:"voice_emotion,omitempty"`

	// Push OK
	PushOKText *string `json:"pushok_text,omitempty"`

	// HLR
	HLRValidity *int `json:"hlt_validity,omitempty"`

	// Ping
	PingValidity *int `json:"ping_validity,omitempty"`
}

type CascadeOption func(p *cascadeParams) error

func CascadeSMS(params *SMSParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "sms")

		p.SMSFrom = &params.From
		p.SMSText = &params.Text
		p.SMSValidity = params.Validity

		return nil
	}
}

func CascadeTelegram(params *TelegramParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "tgauth")

		p.TelegramText = &params.Text
		return nil
	}
}

func CascadeVK(params *VKParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "vk")

		p.VKFrom = &params.From
		p.VKText = &params.Text

		return nil
	}
}

func CascadeViber(params *ViberParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "viber")

		p.ViberFrom = &params.From
		p.ViberText = &params.Text
		p.ViberImageURL = params.ImageURL
		p.ViberButtonText = params.ButtonText
		p.ViberButtonURL = params.ButtonURL

		return nil
	}
}

func CascadeWaitCall(params *WaitCallParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "wcall")

		p.WaitCallText = params.Text
		p.WaitCallValidity = params.Validity

		return nil
	}
}

func CascadeFlashCall(params *FlashCallParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "fcall")

		p.FlashCallText = &params.Text

		return nil
	}
}

func CascadeVoice(params *VoiceParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "voice")

		p.VoiceFrom = &params.From
		p.VoiceText = &params.Text
		p.VoiceVoiceEmotion = params.VoiceEmotion
		p.VoiceVoiceSpeed = params.VoiceSpeed
		p.VoiceVoiceType = params.VoiceType

		return nil
	}
}

func CascadePushOK(params *PushOKParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "pushok")

		p.PushOKText = params.Text

		return nil
	}
}

func CascadeHLR(params *HLRParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "hlr")

		p.HLRValidity = params.Validity

		return nil
	}
}

func CascadePing(params *PingParams) CascadeOption {

	return func(p *cascadeParams) error {

		if err := params.ValidateCascade(); err != nil {
			return err
		}

		p.routeRaw = append(p.routeRaw, "ping")

		p.PingValidity = params.Validity

		return nil
	}
}

func (s *RedSMS) MessageCascade(to string, opts ...CascadeOption) (*MessageResponse, error) {

	params := &cascadeParams{
		To: to,
	}

	params.withDebug(s.debug)

	for _, fn := range opts {
		if err := fn(params); err != nil {
			return nil, err
		}
	}

	params.withRoute(strings.Join(params.routeRaw, ","))

	b, _ := json.Marshal(params)
	fmt.Println(string(b))

	return send[MessageResponse](s, http.MethodPost, sendMessageURL, params)
}
