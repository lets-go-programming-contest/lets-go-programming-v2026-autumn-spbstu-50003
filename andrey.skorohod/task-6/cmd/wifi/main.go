package main

import (
	"log"

	myWifi "github.com/a-sik/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
)

func main() {
	wifiClient, err := wifi.New()
	if err != nil {
		log.Printf("Ошибка при создании wifiClient: %v", err)

		return
	}

	wifiService := myWifi.New(wifiClient)

	addrs, err := wifiService.GetAddresses()
	if err != nil {
		log.Printf("Ошибка при получении адресов: %v", err)

		return
	}

	for _, addr := range addrs {
		log.Println(addr)
	}
}
