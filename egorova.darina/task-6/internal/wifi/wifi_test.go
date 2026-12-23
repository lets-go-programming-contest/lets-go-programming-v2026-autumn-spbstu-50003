package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/require"

	wifilib "github.com/mdlayher/wifi"

	"github.com/egorova.darina/task-6/internal/wifi"
)

var errInterfaces = errors.New("interfaces failed")

type fakeWiFiHandle struct {
	ifaces []*wifilib.Interface
	err    error
}

func (h fakeWiFiHandle) Interfaces() ([]*wifilib.Interface, error) {
	return h.ifaces, h.err
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	mac1, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	mac2, err := net.ParseMAC("66:77:88:99:aa:bb")
	require.NoError(t, err)

	testCases := []struct {
		name   string
		ifaces []*wifilib.Interface
		err    error
		want   []net.HardwareAddr
	}{
		{
			name: "success",
			ifaces: []*wifilib.Interface{
				{Name: "wlan0", HardwareAddr: mac1},
				{Name: "wlan1", HardwareAddr: mac2},
			},
			want: []net.HardwareAddr{mac1, mac2},
		},
		{
			name:   "no interfaces",
			ifaces: []*wifilib.Interface{},
			want:   []net.HardwareAddr{},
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

	testCases := []struct {
		name   string
		ifaces []*wifilib.Interface
		err    error
		want   []string
	}{
		{
			name: "success",
			ifaces: []*wifilib.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name:   "no interfaces",
			ifaces: []*wifilib.Interface{},
			want:   []string{},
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
