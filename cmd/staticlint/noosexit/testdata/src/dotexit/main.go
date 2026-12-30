package main

import . "os"

func main() {
	Exit(3) // want "прямой вызов os.Exit в функции main пакета main запрещён"
}
