package main

import (
"fmt"
"github.com/crackajacknmac/gator/internal/config"
)

func main() {
	mainConfig, err := config.Read()
	if err != nil {
		fmt.Println(err)
		return
	}
	userError := mainConfig.SetUser("CJMac")
	if userError != nil {
		fmt.Println(userError)
		return
	}
	checkConfig, checkError := config.Read()
	if checkError != nil {
		fmt.Println(checkError)
		return
	}
	fmt.Println(checkConfig)
}
