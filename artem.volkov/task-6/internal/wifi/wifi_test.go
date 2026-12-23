package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	"github.com/Wolfmano/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
)

var errInterfaces = errors.New("interfaces unavailable")

type mockWiFi struct {
	interfaces []*mdwifi.Interface
	err        error
	calls      int
}

func (mock *mockWiFi) Interfaces() ([]*mdwifi.Interface, error) {
	mock.calls++

	return mock.interfaces, mock.err
}

func TestWiFiService(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{2, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{2, 0, 0, 0, 0, 2}
	cases := []struct {
		name       string
		interfaces []*mdwifi.Interface
		names      []string
		addresses  []net.HardwareAddr
		err        error
	}{
		{
			name: "preserve order",
			interfaces: []*mdwifi.Interface{
				{Name: "wlan1", HardwareAddr: second},
				{Name: "wlan0", HardwareAddr: first},
			},
			names:     []string{"wlan1", "wlan0"},
			addresses: []net.HardwareAddr{second, first},
		},
		{name: "no interfaces", names: []string{}, addresses: []net.HardwareAddr{}},
		{name: "interface error", err: errInterfaces},
	}

	for _, tc := range cases {
		t.Run("GetNames/"+tc.name, func(t *testing.T) {
			t.Parallel()

			mock := &mockWiFi{interfaces: tc.interfaces, err: tc.err}
			names, err := wifi.New(mock).GetNames()

			if mock.calls != 1 || !errors.Is(err, tc.err) || !reflect.DeepEqual(names, tc.names) {
				t.Fatalf("GetNames() = %v, %v, want %v, %v (calls: %d)", names, err, tc.names, tc.err, mock.calls)
			}
		})

		t.Run("GetAddresses/"+tc.name, func(t *testing.T) {
			t.Parallel()

			mock := &mockWiFi{interfaces: tc.interfaces, err: tc.err}
			addrs, err := wifi.New(mock).GetAddresses()

			if mock.calls != 1 || !errors.Is(err, tc.err) || !reflect.DeepEqual(addrs, tc.addresses) {
				t.Fatalf("GetAddresses() = %v, %v, want %v, %v (calls: %d)", addrs, err, tc.addresses, tc.err, mock.calls)
			}
		})
	}
}
