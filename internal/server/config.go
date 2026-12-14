package server

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	Host string
	Port uint16
}

func NewConfig() *Config {
	c := Config{
		Host: "0.0.0.0",
		Port: 80,
	}

	return &c
}

func (c *Config) LoadFromEnv() *Config {
	if os.Getenv("HOST") != "" {
		c.Host = os.Getenv("HOST")
	}

	if os.Getenv("PORT") != "" {
		p, err := strconv.ParseUint(os.Getenv("PORT"), 10, 64)
		if err != nil {
			log.Fatalln("Failed to set PORT, value:", os.Getenv("PORT"))
		}

		c.Port = uint16(p)
	}

	return c
}
