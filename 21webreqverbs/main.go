package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

func main(){
	fmt.Println("Web Request Verbs in Golang")
	PostFromReq()
}

func GetReq(){
	const url = "http://localhost:4000"
	resp , _ := http.Get(url)
	defer resp.Body.Close()
	fmt.Println("Status code : ", resp.StatusCode)
	fmt.Println("resp.length", resp.ContentLength)
	content , _ :=ioutil.ReadAll(resp.Body)
	fmt.Println("content", string(content))
	var responseString strings.Builder
	val, _ := responseString.Write(content)
	fmt.Println("Length of response string ", val)
	fmt.Println(responseString.String())
}

func PostReq(){
	const url = "http://localhost:4000/post"
	requestBody := strings.NewReader(`{
	"name":"satvik",
	"pog":"Rich"
	}`)
	resp, err := http.Post(url, "application/json", requestBody)
	if err != nil {
		fmt.Println("Error making POST request:", err)
		return
	}
	defer resp.Body.Close()
	content, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}
	fmt.Println("content from post req ", string(content))
}

func PostFromReq(){
	const myurl = "http://localhost:4000/postfrom"
	data := url.Values{}
	data.Add("firstname", "satvik")
	data.Add("lastname", "patil")
	data.Add("email", "sapatil@go.com")

	resp, err := http.PostForm(myurl, data)
	if err != nil {
		fmt.Println("Error making POST form request:", err)
		return
	}
	defer resp.Body.Close()
	content, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}
	fmt.Println(string(content))
}