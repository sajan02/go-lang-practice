package main

import (
	"fmt"
	"io"
	"os"
)

type fileWriter struct{}

func (fileWriter) Write(p []byte) (n int, err error) {
	fmt.Println(string(p))
	return len(p), nil
}
func main() {
	fileName := os.Args[1]
	printFile(fileName)
}

func printFile(fileName string) {
	file, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	writer := fileWriter{}
	io.Copy(writer, file)
}
