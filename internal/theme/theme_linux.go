//go:build linux

package theme

import (
	"context"
	"math"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	portalName          = "org.freedesktop.portal.Desktop"
	portalPath          = dbus.ObjectPath("/org/freedesktop/portal/desktop")
	portalSettingsIface = "org.freedesktop.portal.Settings"
	appearanceNamespace = "org.freedesktop.appearance"
)

func accentColor() string {
	conn, err := dbus.SessionBus()
	if err != nil {
		return ""
	}
	return readPortalAccentColor(conn)
}

func watchColors(ctx context.Context, onChange func(Colors)) {
	go func() {
		// A private connection keeps the signal handler separate from the
		// shared session bus used by other libraries.
		conn, err := dbus.ConnectSessionBus()
		if err != nil {
			return
		}
		defer conn.Close()

		match := []dbus.MatchOption{
			dbus.WithMatchObjectPath(portalPath),
			dbus.WithMatchInterface(portalSettingsIface),
			dbus.WithMatchMember("SettingChanged"),
		}
		if err := conn.AddMatchSignal(match...); err != nil {
			return
		}
		defer conn.RemoveMatchSignal(match...)

		signals := make(chan *dbus.Signal, 8)
		conn.Signal(signals)
		defer conn.RemoveSignal(signals)

		current := colorsFromAccent(readPortalAccentColor(conn))
		for {
			select {
			case <-ctx.Done():
				return
			case signal, ok := <-signals:
				if !ok {
					return
				}
				if !isAccentChange(signal) {
					continue
				}
				next := colorsFromAccent(readPortalAccentColor(conn))
				if next == current {
					continue
				}
				current = next
				onChange(next)
			}
		}
	}()
}

func isAccentChange(signal *dbus.Signal) bool {
	if signal.Name != portalSettingsIface+".SettingChanged" || len(signal.Body) != 3 {
		return false
	}
	namespace, ok := signal.Body[0].(string)
	if !ok || namespace != appearanceNamespace {
		return false
	}
	key, ok := signal.Body[1].(string)
	return ok && key == "accent-color"
}

func readPortalAccentColor(conn *dbus.Conn) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	obj := conn.Object(portalName, portalPath)
	call := obj.CallWithContext(ctx, portalSettingsIface+".ReadOne", 0, appearanceNamespace, "accent-color")
	if call.Err != nil {
		return ""
	}
	var value dbus.Variant
	if err := call.Store(&value); err != nil {
		return ""
	}

	var channels []float64
	switch v := value.Value().(type) {
	case []float64:
		channels = v
	case []interface{}:
		for _, item := range v {
			channel, ok := item.(float64)
			if !ok {
				return ""
			}
			channels = append(channels, channel)
		}
	}
	return portalColor(channels)
}

func portalColor(channels []float64) string {
	if len(channels) != 3 {
		return ""
	}
	for _, channel := range channels {
		if math.IsNaN(channel) || channel < 0 || channel > 1 {
			return ""
		}
	}

	return hexColor(
		colorChannel(channels[0]),
		colorChannel(channels[1]),
		colorChannel(channels[2]),
	)
}

func colorChannel(value float64) uint8 {
	return uint8(math.Round(value * 255))
}
