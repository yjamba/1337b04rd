package main

import (
	"flag"
	"fmt"
)

func main() {
	port:= flag.Int("port", 8080, "port number")
	help:= flag.Bool("help", false, "show help")
	flag.Parse()
	
	if *help {
		fmt.Println("hacker board")
		fmt.Println()
		fmt.Println("Usage:")
		fmt.Println("1337b04rd [--port <N>]")
		fmt.Println("1337b04rd --help")
		fmt.Println()
		fmt.Println("Options:")
		fmt.Println("--help Show this screen.")
		fmt.Println("--port N portn number.")
	}
	
}
