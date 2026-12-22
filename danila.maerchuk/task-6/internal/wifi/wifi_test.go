package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifilib "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"github.com/Winn-p/task-6/internal/wifi"
)

var errInterfaces = errors.New("interfaces unavailable")

type wifiMock struct {
	interfaces []*wifilib.Interface
	err        error
	calls      int
}

func (m *wifiMock) Interfaces() ([]*wifilib.Interface, error) {
	m.calls++

	return m.interfaces, m.err
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("with interfaces", func(t *testing.T) {
		t.Parallel()

		addr1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
		addr2 := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
		ifaces := []*wifilib.Interface{
			{Name: "wlan0", HardwareAddr: addr1},
			{Name: "wlan1", HardwareAddr: addr2},
		}

		service := newMockService(t, ifaces, nil)

		addrs, err := service.GetAddresses()
		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{addr1, addr2}, addrs)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()

		service := newMockService(t, nil, nil)

		addrs, err := service.GetAddresses()
		require.NoError(t, err)
		require.Empty(t, addrs)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		service := newMockService(t, nil, errInterfaces)

		addrs, err := service.GetAddresses()
		require.ErrorIs(t, err, errInterfaces)
		require.Nil(t, addrs)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("with interfaces", func(t *testing.T) {
		t.Parallel()

		addr1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
		addr2 := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
		ifaces := []*wifilib.Interface{
			{Name: "wlan0", HardwareAddr: addr1},
			{Name: "wlan1", HardwareAddr: addr2},
		}

		service := newMockService(t, ifaces, nil)

		names, err := service.GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlan1"}, names)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()

		service := newMockService(t, nil, nil)

		names, err := service.GetNames()
		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		service := newMockService(t, nil, errInterfaces)

		names, err := service.GetNames()
		require.ErrorIs(t, err, errInterfaces)
		require.Nil(t, names)
	})
}

func newMockService(t *testing.T, ifaces []*wifilib.Interface, err error) wifi.WiFiService {
	t.Helper()

	mock := &wifiMock{interfaces: ifaces, err: err}

	t.Cleanup(func() {
		require.Equal(t, 1, mock.calls)
	})

	return wifi.New(mock)
}
