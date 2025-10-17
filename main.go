package main

import (
	"fmt"
	"sync"

	"github.com/ionnotion/go-arkptrs/network"
	"github.com/ionnotion/go-arkptrs/utils"
)

func main() {
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		resp, err := network.GetNetworkConfig("en")
		if err != nil {
			fmt.Println(err)
		}
		utils.LogResponse(resp)
	}()

	go func() {
		defer wg.Done()
		resp, err := network.GetVersionConfig("hu")
		if err != nil {
			fmt.Println(err)
		}
		utils.LogResponse(resp)
	}()

	wg.Wait()
}
