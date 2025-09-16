package server

import (
	"bufio"
	"fmt"
	"net"
)

type Server struct {
	bindOptions BindOptions
}

type BindOptions struct {
	address string
	port    int
}

func NewServer(address string, port int) *Server {
	return &Server{
		bindOptions: BindOptions{
			address: address,
			port:    port,
		},
	}
}

func (s *Server) Listen() error {
	addr := fmt.Sprintf("%s:%d", s.bindOptions.address, s.bindOptions.port)

	listener, err := net.Listen("tcp", addr)

	if err != nil {
		panic("blyat")
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			panic("blyat")
		}
		fmt.Println(bufio.NewReader(conn))
	}
}
