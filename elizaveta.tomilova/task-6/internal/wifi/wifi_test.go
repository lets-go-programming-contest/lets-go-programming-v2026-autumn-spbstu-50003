package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	"github.com/ezttmv/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
)

type mockWiFi struct {
	interfaces []*mdwifi.Interface
	err        error
	calls      int
}

var errInterfaces = errors.New("interfaces unavailable")

func (mock *mockWiFi) Interfaces() ([]*mdwifi.Interface, error) {
	mock.calls++

	return mock.interfaces, mock.err
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	address := net.HardwareAddr{0, 17, 34, 51, 68, 85}
	cases := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []net.HardwareAddr
	}{
		{"addresses", []*mdwifi.Interface{{HardwareAddr: address}}, nil, []net.HardwareAddr{address}},
		{"empty", nil, nil, []net.HardwareAddr{}},
		{"error", nil, errInterfaces, nil},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mock := &mockWiFi{interfaces: testCase.interfaces, err: testCase.err}
			addresses, err := wifi.New(mock).GetAddresses()

			if !errors.Is(err, testCase.err) {
				t.Errorf("error = %v, want %v", err, testCase.err)
			}

			if !reflect.DeepEqual(addresses, testCase.want) {
				t.Errorf("addresses = %v, want %v", addresses, testCase.want)
			}

			if mock.calls != 1 {
				t.Errorf("Interfaces called %d times, want 1", mock.calls)
			}
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []string
	}{
		{"names", []*mdwifi.Interface{{Name: "wlan0"}, {Name: "wlan1"}}, nil, []string{"wlan0", "wlan1"}},
		{"empty", nil, nil, []string{}},
		{"error", nil, errInterfaces, nil},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mock := &mockWiFi{interfaces: testCase.interfaces, err: testCase.err}
			names, err := wifi.New(mock).GetNames()

			if !errors.Is(err, testCase.err) {
				t.Errorf("error = %v, want %v", err, testCase.err)
			}

			if !reflect.DeepEqual(names, testCase.want) {
				t.Errorf("names = %v, want %v", names, testCase.want)
			}

			if mock.calls != 1 {
				t.Errorf("Interfaces called %d times, want 1", mock.calls)
			}
		})
	}
}
