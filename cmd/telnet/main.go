package main

import (
	"telnet-go/internal/app"
	"telnet-go/internal/config"
)

func main() {
	cfg := config.MustLoad()
	telnetApp := app.New(cfg)
	telnetApp.Run()
}
