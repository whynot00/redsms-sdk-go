package redsms

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
)

var baseURL = &url.URL{
	Scheme: "https",
	Host:   "cp.redsms.ru",
	Path:   "api",
}

type smsConfig struct {
	Debug bool
	Login string
	Token string
	TS    string
}

type RedSMS struct {
	token  string
	ts     string
	login  string
	secret string

	client *http.Client
	debug  bool
}

func New(login, token string, opts ...InitialOption) (*RedSMS, error) {

	if token == "" {
		return nil, errors.New("token is required")
	}

	if login == "" {
		return nil, errors.New("login is required")
	}

	config := &smsConfig{
		Token: token,
		Login: login,
	}

	for _, fn := range opts {
		fn(config)
	}

	secret := md5.Sum([]byte(config.TS + config.Token))

	return &RedSMS{
		token:  config.Token,
		ts:     config.TS,
		debug:  config.Debug,
		login:  config.Login,
		client: &http.Client{},
		secret: hex.EncodeToString(secret[:]),
	}, nil
}

type Response struct {
	Body       []byte
	StatusCode int
}

func (s *RedSMS) do(req *http.Request) (*Response, error) {
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return &Response{
		Body:       body,
		StatusCode: resp.StatusCode,
	}, nil
}

func (s *RedSMS) сreateRequest(method string, endpoint string, body any) (*http.Request, error) {

	path := baseURL.JoinPath(endpoint)

	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, path.String(), bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}

	s.writeHeaders(req)

	return req, nil
}

func (s *RedSMS) writeHeaders(req *http.Request) {

	req.Header.Set("login", s.login)
	req.Header.Set("Content-Type", "application/json")

	req.Header.Set("ts", s.ts)
	req.Header.Set("secret", s.secret)

	req.Header.Set("User-Agent", fmt.Sprintf(
		"RedSMS-GoSDK/1.0 (%s; %s; Go %s)",
		runtime.GOOS, runtime.GOARCH, runtime.Version(),
	))

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Charset", "utf-8")
	req.Header.Set("Connection", "keep-alive")
}

func (s *RedSMS) parseNotOK(resp *Response) error {

	var apiErr apiError
	if err := json.Unmarshal(resp.Body, &apiErr); err != nil {
		return err
	}

	apiErr.StatusCode = resp.StatusCode

	switch resp.StatusCode {
	case http.StatusBadRequest:
		apiErr.Base = ErrBadRequest

	case http.StatusUnauthorized:
		apiErr.Base = ErrInvalidAuthentication

	case http.StatusNotFound:
		apiErr.Base = ErrInvalidRequestURL

	case 420:
		apiErr.Base = ErrInsufficientFunds

	case http.StatusInternalServerError:
		apiErr.Base = ErrInternalServer
	}

	return &apiErr
}

func send[T any](s *RedSMS, method, path string, body any) (*T, error) {

	req, err := s.сreateRequest(method, path, body)
	if err != nil {
		return nil, err
	}

	resp, err := s.do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, s.parseNotOK(resp)
	}

	var v T
	if err := json.Unmarshal(resp.Body, &v); err != nil {
		return nil, err
	}

	return &v, nil
}
