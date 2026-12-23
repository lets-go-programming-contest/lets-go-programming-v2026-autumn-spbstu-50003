package wifi

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

type fakeWiFiHandle struct {
	ifaces []*wifi.Interface
	err    error
}

func (f fakeWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	return f.ifaces, f.err
}

type wifiTestCase struct {
	name    string
	handle  fakeWiFiHandle
	want    any
	wantErr string
}

func TestGetAddresses(t *testing.T) {
	mac1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	mac2 := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	testCases := []wifiTestCase{
		{
			name: "success",
			handle: fakeWiFiHandle{ifaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: mac1},
				{Name: "wlan1", HardwareAddr: mac2},
			}},
			want: []net.HardwareAddr{mac1, mac2},
		},
		{
			name:   "no interfaces",
			handle: fakeWiFiHandle{},
			want:   []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			handle:  fakeWiFiHandle{err: errors.New("boom")},
			wantErr: "getting interfaces",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			service := New(tc.handle)
			got, err := service.GetAddresses()

			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want.([]net.HardwareAddr), got)
		})
	}
}

func TestGetNames(t *testing.T) {
	testCases := []wifiTestCase{
		{
			name: "success",
			handle: fakeWiFiHandle{ifaces: []*wifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			}},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name:   "no interfaces",
			handle: fakeWiFiHandle{},
			want:   []string{},
		},
		{
			name:    "interfaces error",
			handle:  fakeWiFiHandle{err: errors.New("boom")},
			wantErr: "getting interfaces",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			service := New(tc.handle)
			got, err := service.GetNames()

			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want.([]string), got)
		})
	}
}
