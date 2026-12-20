package wifi_test

import (
	"net"
	"testing"

	mywifi "github.com/daniilkabisev/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ifaceNamePrimary   = "wlan0"
	ifaceNameSecondary = "wlan1"
	macPrimary         = "00:11:22:33:44:55"
	macSecondary       = "aa:bb:cc:dd:ee:ff"

	interfacesMethod = "Interfaces"
	errMsgGetIfaces  = "getting interfaces"

	firstIfaceIndex  = 1
	secondIfaceIndex = 2
)

func mustParseMAC(t *testing.T, raw string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(raw)
	require.NoError(t, err)

	return addr
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	firstMAC := mustParseMAC(t, macPrimary)
	secondMAC := mustParseMAC(t, macSecondary)

	cases := []struct {
		name          string
		interfaces    []*wifi.Interface
		mockErr       error
		expectedAddrs []net.HardwareAddr
	}{
		{
			name: "returns hardware addresses for interfaces",
			interfaces: []*wifi.Interface{
				{
					Index:        firstIfaceIndex,
					Name:         ifaceNamePrimary,
					HardwareAddr: firstMAC,
				},
				{
					Index:        secondIfaceIndex,
					Name:         ifaceNameSecondary,
					HardwareAddr: secondMAC,
				},
			},
			expectedAddrs: []net.HardwareAddr{firstMAC, secondMAC},
		},
		{
			name:          "returns empty slice when no interfaces found",
			interfaces:    []*wifi.Interface{},
			expectedAddrs: []net.HardwareAddr{},
		},
		{
			name:       "returns wrapped error when interfaces call fails",
			interfaces: nil,
			mockErr:    assert.AnError,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := &wifiHandleMock{}
			mockHandle.On(interfacesMethod).Return(testCase.interfaces, testCase.mockErr).Once()

			service := mywifi.New(mockHandle)
			addrs, err := service.GetAddresses()

			if testCase.mockErr != nil {
				require.ErrorIs(t, err, testCase.mockErr)
				require.ErrorContains(t, err, errMsgGetIfaces)
				require.Nil(t, addrs)
				mockHandle.AssertExpectations(t)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedAddrs, addrs)
			mockHandle.AssertExpectations(t)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name          string
		interfaces    []*wifi.Interface
		mockErr       error
		expectedNames []string
	}{
		{
			name: "returns interface names",
			interfaces: []*wifi.Interface{
				{
					Index: firstIfaceIndex,
					Name:  ifaceNamePrimary,
				},
				{
					Index: secondIfaceIndex,
					Name:  ifaceNameSecondary,
				},
			},
			expectedNames: []string{ifaceNamePrimary, ifaceNameSecondary},
		},
		{
			name:          "returns empty slice when no interfaces found",
			interfaces:    []*wifi.Interface{},
			expectedNames: []string{},
		},
		{
			name:       "returns wrapped error when interfaces call fails",
			interfaces: nil,
			mockErr:    assert.AnError,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := &wifiHandleMock{}
			mockHandle.On(interfacesMethod).Return(testCase.interfaces, testCase.mockErr).Once()

			service := mywifi.New(mockHandle)
			names, err := service.GetNames()

			if testCase.mockErr != nil {
				require.ErrorIs(t, err, testCase.mockErr)
				require.ErrorContains(t, err, errMsgGetIfaces)
				require.Nil(t, names)
				mockHandle.AssertExpectations(t)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedNames, names)
			mockHandle.AssertExpectations(t)
		})
	}
}
