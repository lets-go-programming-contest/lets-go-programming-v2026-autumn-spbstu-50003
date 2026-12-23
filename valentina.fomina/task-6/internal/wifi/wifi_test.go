package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"valentina.fomina/task-6/internal/wifi"
)

var errDriverFailure = errors.New("wifi driver error")

type mockHandle struct {
	mock.Mock
}

func (m *mockHandle) Interfaces() ([]*mdwifi.Interface, error) {
	args := m.Called()

	var list []*mdwifi.Interface
	if raw := args.Get(0); raw != nil {
		list, _ = raw.([]*mdwifi.Interface)
	}

	if err := args.Error(1); err != nil {
		return list, fmt.Errorf("mock interfaces: %w", err)
	}

	return list, nil
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	macA, err := net.ParseMAC("0a:1b:2c:3d:4e:5f")
	require.NoError(t, err)

	macB, err := net.ParseMAC("1a:2b:3c:4d:5e:6f")
	require.NoError(t, err)

	scenarios := []struct {
		name      string
		ifaces    []*mdwifi.Interface
		mockErr   error
		wantAddrs []net.HardwareAddr
	}{
		{
			name: "multiple_interfaces",
			ifaces: []*mdwifi.Interface{
				{Name: "wlp3s0", HardwareAddr: macA},
				{Name: "wlp4s0", HardwareAddr: macB},
			},
			mockErr:   nil,
			wantAddrs: []net.HardwareAddr{macA, macB},
		},
		{
			name:      "no_interfaces",
			ifaces:    []*mdwifi.Interface{},
			mockErr:   nil,
			wantAddrs: []net.HardwareAddr{},
		},
		{
			name:      "driver_error",
			ifaces:    nil,
			mockErr:   errDriverFailure,
			wantAddrs: nil,
		},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()

			mh := new(mockHandle)
			mh.On("Interfaces").Return(sc.ifaces, sc.mockErr).Once()

			service := wifi.New(mh)
			got, err := service.GetAddresses()

			if sc.mockErr != nil {
				require.ErrorIs(t, err, sc.mockErr)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, sc.wantAddrs, got)
			}

			mh.AssertExpectations(t)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	scenarios := []struct {
		name      string
		ifaces    []*mdwifi.Interface
		mockErr   error
		wantNames []string
	}{
		{
			name: "multiple_interfaces",
			ifaces: []*mdwifi.Interface{
				{Name: "wlp3s0"},
				{Name: "wlan2"},
				{Name: "br0"},
			},
			mockErr:   nil,
			wantNames: []string{"wlp3s0", "wlan2", "br0"},
		},
		{
			name:      "no_interfaces",
			ifaces:    []*mdwifi.Interface{},
			mockErr:   nil,
			wantNames: []string{},
		},
		{
			name:      "driver_error",
			ifaces:    nil,
			mockErr:   errDriverFailure,
			wantNames: nil,
		},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()

			mh := new(mockHandle)
			mh.On("Interfaces").Return(sc.ifaces, sc.mockErr).Once()

			service := wifi.New(mh)
			got, err := service.GetNames()

			if sc.mockErr != nil {
				require.ErrorIs(t, err, sc.mockErr)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, sc.wantNames, got)
			}

			mh.AssertExpectations(t)
		})
	}
}
