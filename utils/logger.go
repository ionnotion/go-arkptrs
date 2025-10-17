package utils

import (
	"fmt"
	"net/http"
)

func LogResponse(resp *http.Response) {
	fmt.Println(resp.StatusCode, ": ", resp.Status)
	fmt.Println(resp.Request.URL)
	for k, v := range resp.Header {
		fmt.Printf("%v : %v\n", k, v)
	}
	b, _ := ParseBody(&resp.Body)
	fmt.Println(b)
}
