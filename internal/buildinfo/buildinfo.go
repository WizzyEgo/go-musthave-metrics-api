// Package buildinfo выводит информацию о сборке приложения.
package buildinfo

import (
	"cmp"
	"fmt"
	"io"
)

// notAvailable выводится вместо пустого значения.
const notAvailable = "N/A"

// Print записывает в w версию, дату и коммит сборки, каждое значение
// на отдельной строке. Пустые значения заменяются на "N/A".
func Print(w io.Writer, version, date, commit string) {
	fmt.Fprintf(w, "Build version: %s\nBuild date: %s\nBuild commit: %s\n",
		cmp.Or(version, notAvailable),
		cmp.Or(date, notAvailable),
		cmp.Or(commit, notAvailable),
	)
}
