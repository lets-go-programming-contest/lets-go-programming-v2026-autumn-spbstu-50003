package wifi_test

import (
	"errors"
	"net"
	"slices"
	"testing"

	"github.com/mdlayher/wifi"
	servicewifi "github.com/neBr3aD/task-6/internal/wifi"
)

type wifiStub struct {
	interfaces []*wifi.Interface
	err        error
}

func (stub wifiStub) Interfaces() ([]*wifi.Interface, error) {

	return stub.interfaces, stub.err
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("returns addresses in order", func(t *testing.T) {
		t.Parallel()

		first := net.HardwareAddr{0x02, 0, 0, 0, 0, 0x10}
		second := net.HardwareAddr{0x02, 0, 0, 0, 0, 0x01}
		service := servicewifi.New(wifiStub{interfaces: []*wifi.Interface{
			{Name: "wlan1", HardwareAddr: first},
			{Name: "wlan0", HardwareAddr: second},
		}})

		got, err := service.GetAddresses()
		if err != nil {
			t.Fatalf("GetAddresses() error = %v", err)
		}
		want := []net.HardwareAddr{first, second}
		if !slices.EqualFunc(got, want, slices.Equal[net.HardwareAddr]) {
			t.Errorf("GetAddresses() = %v, want %v", got, want)
		}
	})

	t.Run("returns interface error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("cannot list interfaces")
		service := servicewifi.New(wifiStub{err: wantErr})
		got, err := service.GetAddresses()
		if got != nil || !errors.Is(err, wantErr) {
			t.Errorf("GetAddresses() = (%v, %v), want (nil, %v)", got, err, wantErr)
		}
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("returns names in order", func(t *testing.T) {
		t.Parallel()

		service := servicewifi.New(wifiStub{interfaces: []*wifi.Interface{
			{Name: "wlan1"},
			{Name: "wlan0"},
		}})
		got, err := service.GetNames()
		if err != nil {
			t.Fatalf("GetNames() error = %v", err)
		}
		want := []string{"wlan1", "wlan0"}
		if !slices.Equal(got, want) {
			t.Errorf("GetNames() = %v, want %v", got, want)
		}
	})

	t.Run("returns interface error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("cannot list interfaces")
		service := servicewifi.New(wifiStub{err: wantErr})
		got, err := service.GetNames()
		if got != nil || !errors.Is(err, wantErr) {
			t.Errorf("GetNames() = (%v, %v), want (nil, %v)", got, err, wantErr)
		}
	})
}
