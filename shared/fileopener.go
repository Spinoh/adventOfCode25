package shared

import (
	"bufio"
	"fmt"
	"os"
)

func LoadFile(pathToFile string) ([]string, error) {
	file, err := os.Open(pathToFile)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	buf := bufio.NewScanner(file)
	lines := make([]string, 0, 10)

	for buf.Scan() {
		lines = append(lines, buf.Text())
	}

	return lines, nil
}

func BufferFileReader(pathToFile string) (<-chan string, error) {
	file, err := os.Open(pathToFile)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}

	buf := bufio.NewScanner(file)

	lineChannel := make(chan string)

	go func(buf *bufio.Scanner, lineChannel chan string) {
		for buf.Scan() {
			lineChannel <- buf.Text()
		}

		close(lineChannel)
		file.Close()

	}(buf, lineChannel)

	return lineChannel, nil
}
