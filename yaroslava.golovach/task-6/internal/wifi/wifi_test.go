package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"yaroslava.golovach/task-6/internal/wifi"
)

func TestNewWiFiService(t *testing.T) {
	t.Parallel()

	mockHandle := &MockWiFiHandle{}
	svc := wifi.New(mockHandle)
	require.Equal(t, mockHandle, svc.WiFi)
}

func TestWiFiService_GetAddresses_Success(t *testing.T) {
	t.Parallel()

	mac1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	mac2 := net.HardwareAddr{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}

	mockHandle := &MockWiFiHandle{}
	mockHandle.On("Interfaces").Return([]*mdwifi.Interface{
		{Name: "wlan0", HardwareAddr: mac1},
		{Name: "wlan1", HardwareAddr: mac2},
	}, nil)

	svc := wifi.New(mockHandle)
	addrs, err := svc.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{mac1, mac2}, addrs)
	mockHandle.AssertExpectations(t)
}

func TestWiFiService_GetAddresses_Empty(t *testing.T) {
	t.Parallel()

	mockHandle := &MockWiFiHandle{}
	mockHandle.On("Interfaces").Return([]*mdwifi.Interface{}, nil)

	svc := wifi.New(mockHandle)
	addrs, err := svc.GetAddresses()

	require.NoError(t, err)
	require.Empty(t, addrs)
	mockHandle.AssertExpectations(t)
}

func TestWiFiService_GetAddresses_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("interfaces failed")

	mockHandle := &MockWiFiHandle{}
	mockHandle.On("Interfaces").Return(nil, expectedErr)

	svc := wifi.New(mockHandle)
	addrs, err := svc.GetAddresses()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, addrs)
	mockHandle.AssertExpectations(t)
}

func TestWiFiService_GetNames_Success(t *testing.T) {
	t.Parallel()

	mockHandle := &MockWiFiHandle{}
	mockHandle.On("Interfaces").Return([]*mdwifi.Interface{
		{Name: "wlan0"},
		{Name: "eth0"},
	}, nil)

	svc := wifi.New(mockHandle)
	names, err := svc.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "eth0"}, names)
	mockHandle.AssertExpectations(t)
}

func TestWiFiService_GetNames_Empty(t *testing.T) {
	t.Parallel()

	mockHandle := &MockWiFiHandle{}
	mockHandle.On("Interfaces").Return([]*mdwifi.Interface{}, nil)

	svc := wifi.New(mockHandle)
	names, err := svc.GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
	mockHandle.AssertExpectations(t)
}

func TestWiFiService_GetNames_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("interfaces failed")

	mockHandle := &MockWiFiHandle{}
	mockHandle.On("Interfaces").Return(nil, expectedErr)

	svc := wifi.New(mockHandle)
	names, err := svc.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	mockHandle.AssertExpectations(t)
}
