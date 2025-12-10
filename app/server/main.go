package main

import (
	"encoding/json"
	"fmt"
	"kvstore/config"
	"kvstore/app"
	"os"
	"strings"
)

func main() {

	config := config.Config{
		Port: 0,
	}

	if len(os.Args) > 1 {
		for _, arg := range os.Args[1:] {

			splitted := strings.Split(arg, "=")
			left := strings.TrimSpace(splitted[0])
			if left == "env" {
				right := strings.TrimSpace(splitted[1])
				content, err := os.ReadFile(right)
				if err != nil {
					fmt.Printf("Error reading file: %v\n", err)
					return
				}
				err = json.Unmarshal(content, &config)
				if err != nil {
					fmt.Printf("Error unmarshalling file: %v\n", err)
					return
				}
			}

		}
	}

	if config.Port == 0 {
		panic("Port not set. Please ensure that there is at least configuration file set.")
	}

	app := app.NewApp(config)
	app.Start()
}
