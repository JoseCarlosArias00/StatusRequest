package main

import (
	"fmt"
	http "net/http"
)

func main() {
	links := []string{
		"http://google.com",
		"http://facebook.com",
		"http://stackoverflow.com",
		"http://golang.org",
		"http://amazon.com",
	}
	for _, link := range links {
		go checkLink(link)
	}
}
func checkLink(link string) {
	_, err := http.Get(link)
	if err != nil {
		fmt.Println("Error occurred while checking link:", link)
	} else {
		fmt.Println("Link is working:", link)
	}
	fmt.Println(link, "is up and running")
}
