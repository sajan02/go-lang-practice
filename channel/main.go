package main

import (
	netHttp "net/http"
)

func main() {
	links := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.twitter.com",
		"https://www.linkedin.com",
		"https://www.github.com",
	}

	channel := make(chan string)

	for _, link := range links {
		go checkLink(link, channel)
	}

	// for i := 0; i < len(links); i++ {
	// 	fmt.Println(<-channel)
	// }

	// for msg := range channel {
	// 	println(msg)
	// }

	// for l := range channel {
	// 	go func(link string) {
	// 		time.Sleep(10 * time.Second)
	// 		checkLink(link, channel)
	// 	}(l)
	// }
}

func checkLink(link string, c chan string) {
	_, err := netHttp.Get(link)
	if err != nil {
		println(link, " might be down!")
		c <- link
		return
	}
	println(link, " is up!")
	c <- link
}
