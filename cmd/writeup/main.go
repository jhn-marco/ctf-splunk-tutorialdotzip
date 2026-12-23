// Command writeup regenerates docs/WRITEUP.md from the current tickets and CTF
// progress. The server also does this automatically on every ticket action.
package main

import (
	"fmt"
	"log"

	"splunk-ticketing/internal/ticketing"
)

func main() {
	changed, err := ticketing.RefreshWriteup()
	if err != nil {
		log.Fatal(err)
	}
	if changed {
		fmt.Println("docs/WRITEUP.md updated")
	} else {
		fmt.Println("docs/WRITEUP.md unchanged")
	}
}
