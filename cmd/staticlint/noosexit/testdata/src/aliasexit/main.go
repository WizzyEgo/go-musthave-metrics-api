package main

import o "os"

func main() {
	o.Exit(2) // want "прямой вызов os.Exit в функции main пакета main запрещён"
}
