package app

import (
	"fmt"
	"kvstore/config"
	"kvstore/internals/network"
	"kvstore/internals/parsers"
	"net"
)

type App struct {
	connection network.Connection
	peers []network.Peer
}

func NewApp(config config.Config) *App {
	return &App{
		connection: network.Connection{
			Config: config,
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

		payload := buffer[:n]
		parsedPayload := parsers.NewParse(payload)
		parsedPayload.Parse()
		fmt.Println(parsedPayload)
	}
}
