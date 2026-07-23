package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "http://services.explorecalifornia.org/json/tours.php"

func main() {
	fmt.Println("Network requests")
	client := http.Client{}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	checkError(err)
	resp, err := client.Do(req)
	checkError(err)
	defer resp.Body.Close()

	fmt.Printf("Response type:%T\n:", resp)

	bytes, err := io.ReadAll(resp.Body)
	checkError(err)
	content := string(bytes)
	fmt.Println(content)

}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
