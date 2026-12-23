package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

type WiFiHandle interface {
	Interfaces() ([]*wifi.Interface, error)
}

type WiFiService struct {
	WiFi WiFiHandle
}

func New(handle WiFiHandle) WiFiService {

	return WiFiService{WiFi: handle}
}

func (service WiFiService) GetAddresses() ([]net.HardwareAddr, error) {
	interfaces, err := service.WiFi.Interfaces()
	if err != nil {

		return nil, fmt.Errorf("getting interfaces: %w", err)
	}

	addresses := make([]net.HardwareAddr, len(interfaces))
	for i := 0; i < len(interfaces); i++ {
		addresses[i] = interfaces[i].HardwareAddr
	}

	return addresses, nil
}

func (service WiFiService) GetNames() ([]string, error) {
	interfaces, err := service.WiFi.Interfaces()
	if err != nil {

		return nil, fmt.Errorf("getting interfaces: %w", err)
	}

	names := make([]string, len(interfaces))
	for i := 0; i < len(interfaces); i++ {
		names[i] = interfaces[i].Name
	}

	return names, nil
}
