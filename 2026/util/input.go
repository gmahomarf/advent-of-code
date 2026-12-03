package util

import (
	"log"
	"os"
	"path/filepath"
)

func readFile(path string) []byte {
	os.Chdir(filepath.Dir(os.Args[0]))
	reader, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}

	return reader
}

func ReadInput(suf ...string) []byte {
	return readFile("./input.txt")
}

func ReadExampleInput(suf ...string) []byte {
	var s string
	if len(suf) == 0 {
		s = ""
	} else {
		s = suf[0]
	}
	return readFile("./input-ex" + s + ".txt")
}
