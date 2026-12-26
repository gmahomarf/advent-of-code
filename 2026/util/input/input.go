package input

import (
	"bufio"
	"iter"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func InputLines(suf ...string) iter.Seq[string] {
	return inputLines("input.txt")
}

func ExampleInputLines(suf ...string) iter.Seq[string] {
	var s string
	if len(suf) == 0 {
		s = ""
	} else {
		s = suf[0]
	}
	return inputLines("./input-ex" + s + ".txt")
}

func InputLinesBytes(suf ...string) iter.Seq[[]byte] {
	return inputLinesBytes("input.txt")
}

func ExampleInputLinesBytes(suf ...string) iter.Seq[[]byte] {
	var s string
	if len(suf) == 0 {
		s = ""
	} else {
		s = suf[0]
	}
	return inputLinesBytes("./input-ex" + s + ".txt")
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

func InputAsSingleLineBytes(suf ...string) []byte {
	return inputAsSingleLineBytes("input.txt")
}

func ExampleInputAsSingleLineBytes(suf ...string) []byte {
	var s string
	if len(suf) == 0 {
		s = ""
	} else {
		s = suf[0]
	}
	return inputAsSingleLineBytes("./input-ex" + s + ".txt")
}

func InputAsSingleLine(suf ...string) string {
	return inputAsSingleLine("input.txt")
}

func ExampleInputAsSingleLine(suf ...string) string {
	var s string
	if len(suf) == 0 {
		s = ""
	} else {
		s = suf[0]
	}
	return inputAsSingleLine("./input-ex" + s + ".txt")
}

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

func inputLines(path string) iter.Seq[string] {
	return func(yield func(string) bool) {
		file, _ := os.Open(filepath.Join(filepath.Dir(os.Args[0]), path))
		scanner := bufio.NewScanner(file)
		defer file.Close()

		for scanner.Scan() {
			s := scanner.Text()
			if !yield(s) {
				return
			}
		}

		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}

	}
}

func inputLinesBytes(path string) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		file, _ := os.Open(filepath.Join(filepath.Dir(os.Args[0]), path))
		scanner := bufio.NewScanner(file)
		defer file.Close()

		for scanner.Scan() {
			s := scanner.Bytes()
			if !yield(s) {
				return
			}
		}

		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}

	}
}

func inputAsSingleLineBytes(path string) []byte {
	r := make([]byte, 0)
	for line := range inputLinesBytes(path) {
		r = slices.Concat(r, line)
	}

	return r
}

func inputAsSingleLine(path string) string {
	r := strings.Builder{}
	for line := range inputLines(path) {
		r.WriteString(line)
	}

	return r.String()
}
