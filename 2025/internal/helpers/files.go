package helpers

import (
	"os"
	"strings"
)

func ReadAndSplitFile(filename string) ([]string, error) {
	b, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(b), "\n"), nil
}
