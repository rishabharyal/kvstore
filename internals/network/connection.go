package network

import (
	"fmt"
	"kvstore/app"
	"net"
)

type Connection struct {
	config app.Config
}

func (c *Connection) Listen(callback func(net.Conn))  error {
	listener, err := net.Listen("tcp", c.config.Address+ ":" + c.config.Port)
	if err != nil {
		return err
	}
	defer listener.Close()

	fmt.Println("Server is listening on port 8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		go callback(conn)
	}
}
