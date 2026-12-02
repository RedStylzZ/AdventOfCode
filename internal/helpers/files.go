package helpers

import (
	"os"
	"strings"
)

func ReadAndSplitFile(filename string, separator ...string) ([]string, error) {
	sep := "\n"
	if len(separator) > 0 {
		sep = separator[0]
	}
	b, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(b), sep), nil
}
