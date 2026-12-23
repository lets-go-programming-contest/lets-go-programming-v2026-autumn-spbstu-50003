package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	YOUR_MODULE/internal/wifi
)

var errInterfaces = errors.New("interfaces failed")

type fakeWiFiHandle struct {
	ifaces []*wifi.Interface
	err    error
}

func (h fakeWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	return h.ifaces, h.err
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	mac1, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	mac2, err := net.ParseMAC("66:77:88:99:aa:bb")
	require.NoError(t, err)

	iface1 := &wifi.Interface{Name: "wlan0", HardwareAddr: mac1}
	iface2 := &wifi.Interface{Name: "wlan1", HardwareAddr: mac2}

	testCases := []struct {
		name   string
		ifaces []*wifi.Interface
		err    error
		want   []net.HardwareAddr
	}{
		{
			name:   "success",
			ifaces: []*wifi.Interface{iface1, iface2},
			want:   []net.HardwareAddr{mac1, mac2},
		},
		{
			name: "empty",
			want: []net.HardwareAddr{},
		},
		{
			name: "interfaces error",
			err:  errInterfaces,
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service := wifi.New(fakeWiFiHandle{ifaces: tc.ifaces, err: tc.err})
			got, err := service.GetAddresses()

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	iface1 := &wifi.Interface{Name: "wlan0"}
	iface2 := &wifi.Interface{Name: "wlan1"}

	testCases := []struct {
		name   string
		ifaces []*wifi.Interface
		err    error
		want   []string
	}{
		{
			name:   "success",
			ifaces: []*wifi.Interface{iface1, iface2},
			want:   []string{"wlan0", "wlan1"},
		},
		{
			name: "empty",
			want: []string{},
		},
		{
			name: "interfaces error",
			err:  errInterfaces,
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service := wifi.New(fakeWiFiHandle{ifaces: tc.ifaces, err: tc.err})
			got, err := service.GetNames()

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
