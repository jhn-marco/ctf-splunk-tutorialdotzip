// Command writeup regenerates the public portfolio write-ups in ../writeups
// from the current tickets and CTF progress. The server also does this
// automatically on every ticket action.
package main

import (
	"fmt"
	"log"
	"strings"

	"splunk-ticketing/internal/ticketing"
)

func main() {
	changed, err := ticketing.RefreshWriteup()
	if err != nil {
		log.Fatal(err)
	}
	if len(changed) == 0 {
		fmt.Println("write-ups unchanged")
		return
	}
	fmt.Println("updated:", strings.Join(changed, ", "))
}
