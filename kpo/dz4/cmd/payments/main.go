package main

import (
	"dz4/internal/infrastructure"
	"log"
)

func main() {
	if e := infrastructure.Run("payments"); e != nil {
		log.Fatal(e)
	}
}
