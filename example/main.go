package main

import (
	"github.com/whynot00/redsms-sdk-go"
)

func main() {

	sms, err := redsms.New(
		"whynot00",
		"luxhgthVTTouztMUAhSMEfiu",
		redsms.WithDebugMode(),
	)
	if err != nil {
		panic(err)
	}

	hlrResp, err := sms.MessageHLR(&redsms.HLRParams{
		To: "+79991390743",
	})
	if err != nil {
		panic(err)
	}

}
