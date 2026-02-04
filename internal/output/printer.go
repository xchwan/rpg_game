package output

import (
	"fmt"
	"io"
)

func Print(w io.Writer, result string) {
	fmt.Fprint(w, result)
}
