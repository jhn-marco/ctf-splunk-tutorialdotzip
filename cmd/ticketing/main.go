package main

import (
	"log"

	"splunk-ticketing/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
