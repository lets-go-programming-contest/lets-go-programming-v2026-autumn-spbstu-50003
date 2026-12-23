package wifi_test

import (
	"errors"
	"net"
	"testing"

	"task-6/internal/wifi"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

type wifiScenario struct {
	name      string
	devices   []*mdwifi.Interface
	addresses []net.HardwareAddr
	names     []string
	failure   error
}

func scenarios() []wifiScenario {
	firstMAC := net.HardwareAddr{
		0x10, 0x20, 0x30, 0x40, 0x50, 0x60,
	}

	secondMAC := net.HardwareAddr{
		0xAA, 0xBB, 0xCC, 0x11, 0x22, 0x33,
	}

	return []wifiScenario{
		{
			name: "available_interfaces",
			devices: []*mdwifi.Interface{
				{
					Index:        1,
					Name:         "wlan0",
					HardwareAddr: firstMAC,
				},
				{
					Index:        2,
					Name:         "wlan1",
					HardwareAddr: secondMAC,
				},
			},
			addresses: []net.HardwareAddr{
				firstMAC, secondMAC,
			},
			names: []string{"wlan0", "wlan1"},
		},
		{
			name:      "no_interfaces",
			devices:   []*mdwifi.Interface{},
			addresses: []net.HardwareAddr{},
			names:     []string{},
		},
		{
			name:    "interfaces_error",
			failure: errors.New("network unavailable"),
		},
	}
}

func createWiFiService(
	t *testing.T,
	scenario wifiScenario,
) wifi.WiFiService {
	t.Helper()

	handle := NewMockWiFiHandle(t)

	handle.On("Interfaces").
		Return(scenario.devices, scenario.failure).
		Once()

	return wifi.New(handle)
}

func TestGetAddresses(t *testing.T) {
	for _, scenario := range scenarios() {
		t.Run(scenario.name, func(t *testing.T) {
			service := createWiFiService(t, scenario)

			result, err := service.GetAddresses()

			require.ErrorIs(t, err, scenario.failure)
			require.Equal(t, scenario.addresses, result)
		})
	}
}

func TestGetNames(t *testing.T) {
	for _, scenario := range scenarios() {
		t.Run(scenario.name, func(t *testing.T) {
			service := createWiFiService(t, scenario)

			result, err := service.GetNames()

			require.ErrorIs(t, err, scenario.failure)
			require.Equal(t, scenario.names, result)
		})
	}
}
