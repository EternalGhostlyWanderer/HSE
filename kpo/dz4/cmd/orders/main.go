package main

import (
	"dz4/internal/infrastructure"
	"log"
)

func main() {
	if e := infrastructure.Run("orders"); e != nil {
		log.Fatal(e)
	}
}
