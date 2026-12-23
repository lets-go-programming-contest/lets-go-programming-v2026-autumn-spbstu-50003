package wifi_test

import (
	"errors"
	"fmt"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

var errUnexpectedInterfacesResult = errors.New("unexpected Interfaces result type")

type MockWiFi struct {
	mock.Mock
}

func (m *MockWiFi) Interfaces() ([]*mdwifi.Interface, error) {
	args := m.Called()

	var interfaces []*mdwifi.Interface

	if value := args.Get(0); value != nil {
		result, ok := value.([]*mdwifi.Interface)
		if !ok {
			return nil, fmt.Errorf(
				"%w: %T",
				errUnexpectedInterfacesResult,
				value,
			)
		}

		interfaces = result
	}

	if err := args.Error(1); err != nil {
		return interfaces, fmt.Errorf("mock Interfaces: %w", err)
	}

	return interfaces, nil
}
