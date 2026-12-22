package service

import (
	"github.com/masraga/golang-echo-boilerplate/internal/crypto"
	"github.com/masraga/golang-echo-boilerplate/internal/service/auth"
	"github.com/masraga/golang-echo-boilerplate/internal/service/notification"
	"github.com/masraga/golang-echo-boilerplate/internal/service/oauth"
)

type Service struct {
	AuthService         auth.AuthServiceInterface
	CryptoService       crypto.CryptoServiceInterface
	NotificationService notification.NotificationServiceInterface
	OAuthService        oauth.OAuthServiceInterface
}

type ServiceOpts struct {
	AuthService         auth.AuthServiceInterface
	CryptoService       crypto.CryptoServiceInterface
	NotificationService notification.NotificationServiceInterface
	OAuthService        oauth.OAuthServiceInterface
}

func NewService(opts ServiceOpts) *Service {
	return &Service{
		AuthService:         opts.AuthService,
		CryptoService:       opts.CryptoService,
		NotificationService: opts.NotificationService,
		OAuthService:        opts.OAuthService,
	}
}
