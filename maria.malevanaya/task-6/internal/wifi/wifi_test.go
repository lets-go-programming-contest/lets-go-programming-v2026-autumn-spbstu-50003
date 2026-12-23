package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	"github.com/winkttt/task-6/internal/wifi"
)

const (
	firstInterface  = "wlan0"
	secondInterface = "wlan1"
)

var errNetworkUnavailable = errors.New("network unavailable")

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
					Name:         firstInterface,
					HardwareAddr: firstMAC,
				},
				{
					Index:        2,
					Name:         secondInterface,
					HardwareAddr: secondMAC,
				},
			},
			addresses: []net.HardwareAddr{
				firstMAC, secondMAC,
			},
			names: []string{
				firstInterface, secondInterface,
			},
		},
		{
			name:      "no_interfaces",
			devices:   []*mdwifi.Interface{},
			addresses: []net.HardwareAddr{},
			names:     []string{},
		},
		{
			name:    "interfaces_error",
			failure: errNetworkUnavailable,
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
	t.Parallel()

	for _, scenario := range scenarios() {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			service := createWiFiService(t, scenario)

			result, err := service.GetAddresses()

			require.ErrorIs(t, err, scenario.failure)
			require.Equal(t, scenario.addresses, result)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, scenario := range scenarios() {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			service := createWiFiService(t, scenario)

			result, err := service.GetNames()

			require.ErrorIs(t, err, scenario.failure)
			require.Equal(t, scenario.names, result)
		})
	}
}
