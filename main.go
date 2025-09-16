package main

import "github.com/aidar31/redis/server"

func main() {
	srv := server.NewServer("localhost", 8000)
	srv.Listen()
}
