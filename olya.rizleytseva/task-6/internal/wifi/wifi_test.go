package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"olya.rizleytseva/task-6/internal/wifi"
)

var errMockWiFi = errors.New("wifi adapter error")

type addressesTestCase struct {
	title     string
	mockList  []*mdwifi.Interface
	mockErr   error
	expected  []net.HardwareAddr
	expectErr bool
}

type namesTestCase struct {
	title     string
	mockList  []*mdwifi.Interface
	mockErr   error
	expected  []string
	expectErr bool
}

func TestNewWiFiService(t *testing.T) {
	t.Parallel()

	handle := &MockWiFiHandle{}
	svc := wifi.New(handle)

	require.Equal(t, handle, svc.WiFi)
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	firstMAC := net.HardwareAddr{0x10, 0x20, 0x30, 0x40, 0x50, 0x60}
	secondMAC := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	cases := []addressesTestCase{
		{
			title: "returns hardware addresses",
			mockList: []*mdwifi.Interface{
				{Name: "wlan0", HardwareAddr: firstMAC},
				{Name: "wlan1", HardwareAddr: secondMAC},
			},
			mockErr:   nil,
			expected:  []net.HardwareAddr{firstMAC, secondMAC},
			expectErr: false,
		},
		{
			title:     "returns empty slice when no interfaces",
			mockList:  []*mdwifi.Interface{},
			mockErr:   nil,
			expected:  []net.HardwareAddr{},
			expectErr: false,
		},
		{
			title:     "returns error when handle fails",
			mockList:  nil,
			mockErr:   errMockWiFi,
			expected:  nil,
			expectErr: true,
		},
	}

	for _, testCase := range cases {
		tc := testCase
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			handle := &MockWiFiHandle{}
			handle.On("Interfaces").Return(tc.mockList, tc.mockErr)

			svc := wifi.New(handle)
			actual, err := svc.GetAddresses()

			if tc.expectErr {
				require.ErrorIs(t, err, tc.mockErr)
				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, actual)
			}

			handle.AssertExpectations(t)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	cases := []namesTestCase{
		{
			title: "returns interface names",
			mockList: []*mdwifi.Interface{
				{Name: "wlan0"},
				{Name: "wlp2s0"},
			},
			mockErr:   nil,
			expected:  []string{"wlan0", "wlp2s0"},
			expectErr: false,
		},
		{
			title:     "returns empty slice when no interfaces",
			mockList:  []*mdwifi.Interface{},
			mockErr:   nil,
			expected:  []string{},
			expectErr: false,
		},
		{
			title:     "returns error when handle fails",
			mockList:  nil,
			mockErr:   errMockWiFi,
			expected:  nil,
			expectErr: true,
		},
	}

	for _, testCase := range cases {
		tc := testCase
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			handle := &MockWiFiHandle{}
			handle.On("Interfaces").Return(tc.mockList, tc.mockErr)

			svc := wifi.New(handle)
			actual, err := svc.GetNames()

			if tc.expectErr {
				require.ErrorIs(t, err, tc.mockErr)
				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, actual)
			}

			handle.AssertExpectations(t)
		})
	}
}
