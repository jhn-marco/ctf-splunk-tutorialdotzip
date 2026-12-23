package main

import (
	"log"

	"splunk-ticketing/internal/ticketing"
)

func main() {
	if err := ticketing.Run(); err != nil {
		log.Fatal(err)
	}
}
