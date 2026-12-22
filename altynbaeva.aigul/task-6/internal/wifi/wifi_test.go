package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	mdlayherwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"task-6/internal/wifi"
)

var errInterfaces = errors.New("interfaces error")

type addrTestCase struct {
	name        string
	macs        []string
	expectedErr error
}

type nameTestCase struct {
	name        string
	ifaceNames  []string
	expectedErr error
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testCases := []addrTestCase{
		{
			name:        "success",
			macs:        []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
			expectedErr: nil,
		},
		{
			name:        "interfaces error",
			macs:        nil,
			expectedErr: errInterfaces,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			service := wifi.New(mockHandle)

			mockHandle.On("Interfaces").Return(mockIfacesFromMACs(t, testCase.macs), testCase.expectedErr)

			actualAddrs, err := service.GetAddresses()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, parseMACs(t, testCase.macs), actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []nameTestCase{
		{
			name:        "success",
			ifaceNames:  []string{"eth0", "wlan0"},
			expectedErr: nil,
		},
		{
			name:        "interfaces error",
			ifaceNames:  nil,
			expectedErr: errInterfaces,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			service := wifi.New(mockHandle)

			mockHandle.On("Interfaces").Return(mockIfacesFromNames(testCase.ifaceNames), testCase.expectedErr)

			actualNames, err := service.GetNames()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.ifaceNames, actualNames)
		})
	}
}

func mockIfacesFromMACs(t *testing.T, macs []string) []*mdlayherwifi.Interface {
	t.Helper()

	if macs == nil {
		return nil
	}

	interfaces := make([]*mdlayherwifi.Interface, 0, len(macs))

	for idx, macStr := range macs {
		hwAddr, err := net.ParseMAC(macStr)
		require.NoError(t, err)

		interfaces = append(interfaces, &mdlayherwifi.Interface{
			Index:        idx + 1,
			Name:         fmt.Sprintf("eth%d", idx+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         mdlayherwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		})
	}

	return interfaces
}

func mockIfacesFromNames(names []string) []*mdlayherwifi.Interface {
	if names == nil {
		return nil
	}

	interfaces := make([]*mdlayherwifi.Interface, 0, len(names))

	for idx, ifaceName := range names {
		interfaces = append(interfaces, &mdlayherwifi.Interface{
			Index:        idx + 1,
			Name:         ifaceName,
			HardwareAddr: nil,
			PHY:          1,
			Device:       1,
			Type:         mdlayherwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		})
	}

	return interfaces
}

func parseMACs(t *testing.T, macs []string) []net.HardwareAddr {
	t.Helper()

	addrs := make([]net.HardwareAddr, 0, len(macs))

	for _, macStr := range macs {
		hwAddr, err := net.ParseMAC(macStr)
		require.NoError(t, err)

		addrs = append(addrs, hwAddr)
	}

	return addrs
}
