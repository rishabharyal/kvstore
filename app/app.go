package app

import (
	"kvstore/internals/network"
	"net"
	"fmt"
)

type App struct {
	connection network.Connection
	peers []network.Peer
}

func NewApp(config Config) *App {
	return &App{
		connection: network.Connection{
			config: config
		},
		peers: []network.Peer{},
	}
}

func (app *App) SetPeer(peer network.Peer) {
	app.peers = append(app.peers, peer)
}

func (app *App) Start() {
	err := app.connection.Listen(app.HandleConnection)
	if err != nil {
		panic(err)
	}
}

func (app *App) HandleConnection(conn net.Conn) {
	defer conn.Close()

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Printf("Received:%s\n", buffer[:n])
	}
}
