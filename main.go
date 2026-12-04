package main

import (
	"log"

	"brunofrad/seraphim/cli"
)

func main() {
	if err := cli.Run(); err != nil {
		log.Fatal(err)
	}
}
