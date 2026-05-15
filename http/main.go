package main

import (
	"fmt"
	"io"
	"net/http"
)

type logWriter struct{}

func (logWriter) Write(bs []byte) (int, error) {
	fmt.Println(string(bs))
	fmt.Printf("Just wrote %d bytes\n", len(bs))
	return len(bs), nil
}

func main() {
	resp, err := http.Get("https://www.identxlabs.com")
	if err != nil {
		panic(err)
	}
	fmt.Println("Response status code:", resp.StatusCode)

	// body := make([]byte, 9999999)
	// n, err := resp.Body.Read(body)
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println("Response body:", string(body[:n]))
	lw := logWriter{}
	io.Copy(lw, resp.Body)
}
