package wifi_test

import (
	"errors"
	"fmt"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

var (
	errUnexpectedInterfacesType = errors.New("unexpected interfaces type")
	errWiFiInterfaces           = errors.New("wifi interfaces")
)

type MockWiFiHandle struct {
	mock.Mock
}

func (m *MockWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	args := m.Called()

	var ifaces []*wifi.Interface

	if v := args.Get(0); v != nil {
		typed, ok := v.([]*wifi.Interface)
		if !ok {
			return nil, fmt.Errorf("%w: %T", errUnexpectedInterfacesType, v)
		}

		ifaces = typed
	}

	if err := args.Error(1); err != nil {
		return ifaces, fmt.Errorf("%w: %w", errWiFiInterfaces, err)
	}

	return ifaces, nil
}
