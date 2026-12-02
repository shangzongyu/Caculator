package main

import (
	"log"

	"github.com/shangzongyu/Caculator/internal/desktop"
)

func main() {
	if err := desktop.Run(); err != nil {
		log.Fatal(err)
	}
}
