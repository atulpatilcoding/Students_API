package main

import (
	"fmt"

	"github.com/atulpatilcoding/Students_API/internal/config"
)

func main() {
	//Load config

	cfg := config.MustLoad()

	//Database setup
	//Setup router
	//Setup server

	fmt.Println("Welcome to student API")
	fmt.Println("Hello, World!")

}
