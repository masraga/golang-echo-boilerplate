package server

import (
	"github.com/masraga/golang-echo-boilerplate/internal/service"
)

type Server struct {
	Service *service.Service
}

type ServerOpts struct {
	Service *service.Service
}

func NewServer(opts ServerOpts) *Server {
	return &Server{
		Service: opts.Service,
	}
}
