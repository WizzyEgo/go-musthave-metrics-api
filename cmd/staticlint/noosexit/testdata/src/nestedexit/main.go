package main

import "os"

func main() {
	func() {
		os.Exit(1) // want "прямой вызов os.Exit в функции main пакета main запрещён"
	}()
}
