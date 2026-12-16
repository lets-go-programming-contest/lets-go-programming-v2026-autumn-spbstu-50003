package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifidevice "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"github.com/xmdnx/task-6/internal/wifi"
)

var errInterfaces = errors.New("interfaces unavailable")

type wifiMock struct {
	interfaces []*wifidevice.Interface
	err        error
	calls      int
}

func (handle *wifiMock) Interfaces() ([]*wifidevice.Interface, error) {
	handle.calls++

	return handle.interfaces, handle.err
}

func TestWiFiService(t *testing.T) {
	t.Parallel()

	t.Run("with interfaces", func(t *testing.T) {
		t.Parallel()

		firstAddr := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x01}
		secondAddr := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x02}
		interfaces := []*wifidevice.Interface{
			{Name: "wlan0", HardwareAddr: firstAddr},
			{Name: "wlan1", HardwareAddr: secondAddr},
		}
		service := mockService(t, interfaces, nil)

		addrs, err := service.GetAddresses()
		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{firstAddr, secondAddr}, addrs)

		names, err := service.GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlan1"}, names)
	})

	t.Run("without interfaces", func(t *testing.T) {
		t.Parallel()

		service := mockService(t, nil, nil)

		addrs, err := service.GetAddresses()
		require.NoError(t, err)
		require.Empty(t, addrs)

		names, err := service.GetNames()
		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		service := mockService(t, nil, errInterfaces)

		addrs, err := service.GetAddresses()
		require.ErrorIs(t, err, errInterfaces)
		require.Nil(t, addrs)

		names, err := service.GetNames()
		require.ErrorIs(t, err, errInterfaces)
		require.Nil(t, names)
	})
}

func mockService(t *testing.T, interfaces []*wifidevice.Interface, err error) wifi.WiFiService {
	t.Helper()

	handle := &wifiMock{interfaces: interfaces, err: err}

	t.Cleanup(func() {
		require.Equal(t, 2, handle.calls)
	})

	return wifi.New(handle)
}
