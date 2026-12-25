// Command syncportfolio mirrors investigation data into the public portfolio
// repo (PORTFOLIO_DIR, default ../writeups) and pushes it.
// The ticketing server also does this automatically on every ticket action.
package main

import (
	"fmt"
	"log"

	"splunk-ticketing/internal/ticketing"
)

func main() {
	warn, err := ticketing.SyncPortfolio("sync portfolio")
	if err != nil {
		log.Fatal(err)
	}
	if warn != "" {
		log.Fatal("portfolio sync warning: " + warn)
	}
	fmt.Println("portfolio synced")
}
