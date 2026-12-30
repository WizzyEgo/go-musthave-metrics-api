package main

import "os"

func main() {
	if code := run(); code != 0 {
		exit(code)
	}
}

func run() int {
	return 1
}

func exit(code int) {
	os.Exit(code)
}
