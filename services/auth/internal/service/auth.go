package service

import (
	"errors"
	"strings"
)

const (
	defaultUsername = "student"
	defaultPassword = "student"
	defaultToken    = "demo-token"
	defaultSubject  = "student"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
)

type LoginResult struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

type VerifyResult struct {
	Valid   bool   `json:"valid"`
	Subject string `json:"subject,omitempty"`
	Error   string `json:"error,omitempty"`
}

type Service struct {
	username string
	password string
	token    string
	subject  string
}

func New() *Service {
	return &Service{
		username: defaultUsername,
		password: defaultPassword,
		token:    defaultToken,
		subject:  defaultSubject,
	}
}

func (s *Service) Login(username, password string) (LoginResult, error) {
	if username != s.username || password != s.password {
		return LoginResult{}, ErrInvalidCredentials
	}

	return LoginResult{
		AccessToken: s.token,
		TokenType:   "Bearer",
	}, nil
}

func (s *Service) VerifyAuthorizationHeader(header string) (VerifyResult, error) {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" || parts[1] != s.token {
		return VerifyResult{
			Valid: false,
			Error: ErrUnauthorized.Error(),
		}, ErrUnauthorized
	}

	return VerifyResult{
		Valid:   true,
		Subject: s.subject,
	}, nil
}
