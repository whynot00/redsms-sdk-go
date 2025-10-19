package redsms

import (
	"errors"
	"fmt"
	"strings"
)

var (

	// Status code 400.
	// Не передано ни одного корректного сообщения, либо сработало одно из ограничений.
	//
	// https://docs.redsms.ru/http/limits
	ErrBadRequest = errors.New("no valid messages or request constraints triggered")

	// Status code 401. Недействительная авторизация – проверьте значения заголовков и наличие ограничений белого списка IP в личном кабинете.
	ErrInvalidAuthentication = errors.New("invalid authentication")

	// Status code 404. Некорректный URL запроса – убедитесь, что путь запроса не заканчивается на "/".
	ErrInvalidRequestURL = errors.New("invalid request URL (check trailing slash)")

	// Status code 420 (API custom). Недостаточно средств для отправки сообщения. Только при включённой опции «Не создавать сообщения при недостаточном количестве средств».
	//
	// https://docs.redsms.ru/http/limits/#do-not-create-no-money
	ErrInsufficientFunds = errors.New("insufficient funds to send message")

	// Statuc code 500. Непредвиденная ошибка сервера.
	ErrInternalServer = errors.New("unexpected server error") // 500
)

type apiError struct {
	Base       error
	StatusCode int
	Message    string `json:"error_message"`
	Errors     []struct {
		To      string `json:"to"`
		Message string `json:"message"`
	} `json:"errors"`
}

func (e *apiError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "status code %d, %v: %s", e.StatusCode, e.Base, e.Message)
	for _, item := range e.Errors {
		fmt.Fprintf(&b, " [%s → %s]", item.To, item.Message)
	}
	return b.String()
}

func (e *apiError) Unwrap() error {
	return e.Base
}
