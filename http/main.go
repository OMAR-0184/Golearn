package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	myUrl := "https://insighted.onrender.com/"

	resp, err := http.Get(myUrl)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close() // always close the body when done

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	// Print status and body
	fmt.Println("Status Code:", resp.StatusCode)
	fmt.Println("Response Body:", string(body))

	// Parse the URL correctly
	result, err := url.Parse(myUrl)
	if err != nil {
		panic(err)
	}

	// Print some parsed URL components
	fmt.Println("Scheme:", result.Scheme)
	fmt.Println("Host:", result.Host)
	fmt.Println("Path:", result.Path)
	fmt.Println("Port :", result.Port())

	qparams := result.Query()

	for i := range qparams {
		fmt.Println(i)
	}

}
