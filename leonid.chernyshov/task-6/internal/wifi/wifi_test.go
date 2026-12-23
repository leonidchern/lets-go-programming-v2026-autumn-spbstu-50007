package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "leonid.chernyshov/task-6/internal/wifi"
)

var errExpected = errors.New("ExpectedError")

type wifiTestCase struct {
	name        string
	addrs       []string
	errExpected error
}

func wifiTestData() []wifiTestCase {
	return []wifiTestCase{
		{
			name:  "success",
			addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
		},
		{
			name:        "error",
			errExpected: errExpected,
		},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, testCase := range wifiTestData() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			interfaces := mockIfaces(testCase.addrs)
			mockWiFi.On("Interfaces").Return(interfaces, testCase.errExpected)

			service := myWifi.New(mockWiFi)
			actualAddrs, err := service.GetAddresses()

			if testCase.errExpected != nil {
				require.ErrorIs(t, err, testCase.errExpected)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, parseMACs(testCase.addrs), actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range wifiTestData() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			interfaces := mockIfaces(testCase.addrs)
			mockWiFi.On("Interfaces").Return(interfaces, testCase.errExpected)

			service := myWifi.New(mockWiFi)
			actualNames, err := service.GetNames()

			if testCase.errExpected != nil {
				require.ErrorIs(t, err, testCase.errExpected)
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.Equal(t, interfaceNames(interfaces), actualNames)
		})
	}
}

func mockIfaces(addrs []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for index, addrStr := range addrs {
		hardwareAddr := parseMAC(addrStr)
		if hardwareAddr == nil {
			continue
		}

		interfaces = append(interfaces, &wifi.Interface{
			Index:        index + 1,
			Name:         fmt.Sprintf("eth%d", index+1),
			HardwareAddr: hardwareAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		})
	}

	return interfaces
}

func interfaceNames(interfaces []*wifi.Interface) []string {
	names := make([]string, 0, len(interfaces))

	for _, iface := range interfaces {
		names = append(names, iface.Name)
	}

	return names
}

func parseMACs(macStrings []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStrings))

	for _, macString := range macStrings {
		addrs = append(addrs, parseMAC(macString))
	}

	return addrs
}

func parseMAC(macString string) net.HardwareAddr {
	hardwareAddr, err := net.ParseMAC(macString)
	if err != nil {
		return nil
	}

	return hardwareAddr
}
