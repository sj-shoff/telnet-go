package config

import (
	"flag"
	"log"
	"time"
)

// parse парсит флаги командной строки и аргументы
func (c *Config) parse() {
	flag.DurationVar(&c.Timeout, "timeout", 10*time.Second, "connection timeout")
	flag.Parse()

	args := flag.Args()
	if len(args) != 2 {
		log.Fatal("Usage: go-telnet [--timeout=10s] host port")
	}

	c.Host = args[0]
	c.Port = args[1]
}
