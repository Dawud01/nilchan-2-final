package main

import (
	"coal-mine/mine"
	"coal-mine/server"
)

func main() {
	m := mine.NewMine()
	m.Start()
	s := server.NewServer(m)
	if err := s.Run(":8080"); err != nil {
		return
	}

}
