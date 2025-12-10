package network

import (
	"fmt"
	"kvstore/config"
	"net"
	"strconv"
)

type Connection struct {
	Config config.Config
}

func (c *Connection) Listen(callback func(net.Conn))  error {
	listener, err := net.Listen("tcp", c.Config.Address+ ":" + strconv.Itoa(c.Config.Port))
	if err != nil {
		return err
	}
	defer listener.Close()

	fmt.Println("Server listening on " + c.Config.Address+ ":" + strconv.Itoa(c.Config.Port))

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		go callback(conn)
	}
}
