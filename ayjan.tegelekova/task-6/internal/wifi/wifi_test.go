package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	wifilib "github.com/mdlayher/wifi"

	"task-6/internal/wifi"
)

var errBoom = errors.New("boom")

type fakeWiFi struct {
	ifaces []*wifilib.Interface
	err    error
}

func (fake fakeWiFi) Interfaces() ([]*wifilib.Interface, error) {
	return fake.ifaces, fake.err
}

func TestWiFiServiceGetNames(t *testing.T) {
	t.Parallel()
	firstMAC := net.HardwareAddr{0x10, 0x20, 0x30, 0x40, 0x50, 0x60}
	secondMAC := net.HardwareAddr{0xA0, 0xB0, 0xC0, 0xD0, 0xE0, 0xF0}

	ifaces := []*wifilib.Interface{
		{Name: "wlan0", HardwareAddr: firstMAC},
		{Name: "wlp1s0", HardwareAddr: secondMAC},
	}

	testCases := []struct {
		name    string
		service wifi.WiFiService
		want    []string
		wantErr bool
	}{
		{
			name:    "GetNames: success",
			service: wifi.New(fakeWiFi{ifaces: ifaces}),
			want:    []string{"wlan0", "wlp1s0"},
		},
		{
			name:    "GetNames: interfaces error",
			service: wifi.New(fakeWiFi{err: errBoom}),
			wantErr: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			names, err := testCase.service.GetNames()

			if testCase.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(names, testCase.want) {
				t.Fatalf("names: got %v, want %v", names, testCase.want)
			}
		})
	}
}

func TestWiFiServiceGetAddresses(t *testing.T) {
	t.Parallel()
	firstMAC := net.HardwareAddr{0x10, 0x20, 0x30, 0x40, 0x50, 0x60}
	secondMAC := net.HardwareAddr{0xA0, 0xB0, 0xC0, 0xD0, 0xE0, 0xF0}

	ifaces := []*wifilib.Interface{
		{Name: "wlan0", HardwareAddr: firstMAC},
		{Name: "wlp1s0", HardwareAddr: secondMAC},
	}

	testCases := []struct {
		name    string
		service wifi.WiFiService
		want    []net.HardwareAddr
		wantErr bool
	}{
		{
			name:    "GetAddresses: success",
			service: wifi.New(fakeWiFi{ifaces: ifaces}),
			want:    []net.HardwareAddr{firstMAC, secondMAC},
		},
		{
			name:    "GetAddresses: interfaces error",
			service: wifi.New(fakeWiFi{err: errBoom}),
			wantErr: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			addresses, err := testCase.service.GetAddresses()

			if testCase.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(addresses, testCase.want) {
				t.Fatalf("addresses: got %v, want %v", addresses, testCase.want)
			}
		})
	}
}

func TestWiFiServiceEmpty(t *testing.T) {
	t.Parallel()
	service := wifi.New(fakeWiFi{})

	names, errNames := service.GetNames()
	if errNames != nil || len(names) != 0 {
		t.Fatalf("GetNames empty: %v, %v", names, errNames)
	}

	addresses, errAddrs := service.GetAddresses()
	if errAddrs != nil || len(addresses) != 0 {
		t.Fatalf("GetAddresses empty: %v, %v", addresses, errAddrs)
	}
}
