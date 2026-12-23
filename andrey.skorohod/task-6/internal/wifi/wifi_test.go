package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	wifiservice "github.com/a-sik/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
)

var errInterfaces = errors.New("interfaces error")

func TestNew(t *testing.T) {
	t.Parallel()

	client := new(MockWiFi)
	service := wifiservice.New(client)

	if service.WiFi != client {
		t.Fatal("WiFi client was not assigned")
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		client := new(MockWiFi)

		interfaces := []*mdwifi.Interface{
			{
				Name: "wlan0",
				HardwareAddr: net.HardwareAddr{
					0x00, 0x11, 0x22, 0x33, 0x44, 0x55,
				},
			},
			{
				Name: "wlan1",
				HardwareAddr: net.HardwareAddr{
					0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff,
				},
			},
		}

		client.On("Interfaces").
			Return(interfaces, nil).
			Once()

		want := []net.HardwareAddr{
			{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
			{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
		}

		got, err := wifiservice.New(client).GetAddresses()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}

		client.AssertExpectations(t)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()

		client := new(MockWiFi)

		client.On("Interfaces").
			Return([]*mdwifi.Interface{}, nil).
			Once()

		got, err := wifiservice.New(client).GetAddresses()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(got) != 0 {
			t.Fatalf("expected empty result, got %v", got)
		}

		client.AssertExpectations(t)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		client := new(MockWiFi)

		client.On("Interfaces").
			Return(([]*mdwifi.Interface)(nil), errInterfaces).
			Once()

		got, err := wifiservice.New(client).GetAddresses()
		if !errors.Is(err, errInterfaces) {
			t.Fatalf("got error %v, want %v", err, errInterfaces)
		}

		if got != nil {
			t.Fatalf("expected nil, got %v", got)
		}

		client.AssertExpectations(t)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		client := new(MockWiFi)

		interfaces := []*mdwifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		}

		client.On("Interfaces").
			Return(interfaces, nil).
			Once()

		got, err := wifiservice.New(client).GetNames()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := []string{"wlan0", "wlan1"}

		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}

		client.AssertExpectations(t)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()

		client := new(MockWiFi)

		client.On("Interfaces").
			Return([]*mdwifi.Interface{}, nil).
			Once()

		got, err := wifiservice.New(client).GetNames()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(got) != 0 {
			t.Fatalf("expected empty result, got %v", got)
		}

		client.AssertExpectations(t)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		client := new(MockWiFi)

		client.On("Interfaces").
			Return(([]*mdwifi.Interface)(nil), errInterfaces).
			Once()

		got, err := wifiservice.New(client).GetNames()
		if !errors.Is(err, errInterfaces) {
			t.Fatalf("got error %v, want %v", err, errInterfaces)
		}

		if got != nil {
			t.Fatalf("expected nil, got %v", got)
		}

		client.AssertExpectations(t)
	})
}
