// Command writeup regenerates the public portfolio write-ups in ../writeups
// from the current tickets and CTF progress. The server also does this
// automatically on every ticket action.
package main

import (
	"fmt"
	"log"
	"strings"

	"splunk-ticketing/internal/app"
)

func main() {
	cfg, err := app.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	a := app.New(cfg)
	changed, err := a.RefreshWriteup()
	if err != nil {
		log.Fatal(err)
	}
	if len(changed) == 0 {
		fmt.Println("write-ups unchanged")
		return
	}
	fmt.Println("updated:", strings.Join(changed, ", "))
}
