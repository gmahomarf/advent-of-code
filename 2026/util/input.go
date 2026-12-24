package util

import (
	"bufio"
	"iter"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func readFile(path string) []byte {
	os.Chdir(filepath.Dir(os.Args[0]))
	reader, err := os.ReadFile(path)
	file, _ := os.Open(path)
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	scanner.Text()
	if err != nil {
		log.Fatal(err)
	}

	return reader
}

func ReadInputLineByLine() <-chan string {
	c := make(chan string, 5)
	go func() {
		defer close(c)
		os.Chdir(filepath.Dir(os.Args[0]))
		file, _ := os.Open("input.txt")
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			c <- scanner.Text()
		}

		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
	}()

	return c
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

func Lines(input []byte) iter.Seq[string] {
	return strings.FieldsFuncSeq(string(input), func(s rune) bool { return s == '\n' })
}

// func Lines(input string) iter.Seq[string] {
// 	return strings.FieldsFuncSeq(input, func(s rune) bool { return s == '\n' })
// }
