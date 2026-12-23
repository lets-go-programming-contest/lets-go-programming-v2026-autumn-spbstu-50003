package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/require"

	"test6/internal/wifi"
)

var errBoom = errors.New("boom")

type fakeWiFiHandle struct {
	ifaces []*net.Interface
	err    error
}

func (h fakeWiFiHandle) Interfaces() ([]*net.Interface, error) {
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
		handle fakeWiFiHandle
		want   any
	}{
		{
			name: "success",
			handle: fakeWiFiHandle{ifaces: []*net.Interface{
				{Name: "wlan0", HardwareAddr: mac1},
				{Name: "eth0", HardwareAddr: mac2},
			}},
			want: []net.HardwareAddr{mac1, mac2},
		},
		{
			name:   "handle error",
			handle: fakeWiFiHandle{err: errBoom},
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := wifi.GetAddresses(tc.handle)

			if tc.handle.err != nil {
				require.ErrorIs(t, err, tc.handle.err)

				return
			}

			require.NoError(t, err)

			want, ok := tc.want.([]net.HardwareAddr)
			require.True(t, ok)
			require.Equal(t, want, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		handle fakeWiFiHandle
		want   any
	}{
		{
			name: "success",
			handle: fakeWiFiHandle{ifaces: []*net.Interface{
				{Name: "wlan0"},
				{Name: "eth0"},
			}},
			want: []string{"wlan0", "eth0"},
		},
		{
			name:   "handle error",
			handle: fakeWiFiHandle{err: errBoom},
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := wifi.GetNames(tc.handle)

			if tc.handle.err != nil {
				require.ErrorIs(t, err, tc.handle.err)

				return
			}

			require.NoError(t, err)

			want, ok := tc.want.([]string)
			require.True(t, ok)
			require.Equal(t, want, got)
		})
	}
}
