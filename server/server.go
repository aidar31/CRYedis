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

func NewServer(address string) *Server {
	return &Server{
		bindOptions: BindOptions{
			address: address,
		},
	}
}

func (s *Server) Listen() error {
	addr := s.bindOptions.address

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Accept error: %v\n", err)
			continue
		}
		fmt.Printf("New connection from %s\n", conn.RemoteAddr())
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Connection closed: %v\n", err)
			return
		}

		fmt.Printf("Received from %s: %s", conn.RemoteAddr(), message)

		writer.WriteString("msg: " + message)
		writer.Flush()
	}
}
