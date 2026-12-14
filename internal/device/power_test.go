package device

import (
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
)

func TestParsePowerState(t *testing.T) {
	dumpsys := `
Power Manager Service (dumpsys power)
  mWakefulness=Awake
  mScreenOn=true
  mScreenOnFully=true
  mProximityPositive=true
  mWakefulnessRaw=Awake
`
	p := ParsePowerState(dumpsys)
	if !p.Parsed {
		t.Fatal("expected Parsed=true")
	}
	if p.Wakefulness != "Awake" {
		t.Errorf("Wakefulness=%q want Awake", p.Wakefulness)
	}
	if !p.ScreenOn {
		t.Error("ScreenOn=false want true (must not match mScreenOnFully)")
	}
	if !p.ProximityPositive {
		t.Error("ProximityPositive=false want true")
	}

	asleep := ParsePowerState("  mWakefulness=Asleep\n  mScreenOn=false\n  mProximityPositive=false\n")
	if asleep.Wakefulness != "Asleep" || asleep.ScreenOn || asleep.ProximityPositive || !asleep.Parsed {
		t.Errorf("unexpected asleep state: %+v", asleep)
	}

	missing := ParsePowerState("nothing relevant here\n")
	if missing.Parsed || missing.Wakefulness != "" || missing.ScreenOn || missing.ProximityPositive {
		t.Errorf("expected zero state for empty dump, got %+v", missing)
	}
}

func TestSelectTargetTransportPreference(t *testing.T) {
	usbSerial := testSerial("XR000040")
	wifiEndpoint := "192.0.2.10:15555" // RFC 5737 documentation address

	devs := []adb.Device{
		{Serial: wifiEndpoint, State: "device", Transport: "wifi"},
		{Serial: usbSerial, State: "device", Transport: "usb"},
	}

	any := SelectTarget(devs, "any")
	if !any.Online || any.Serial != usbSerial || any.Transport != "usb" {
		t.Errorf("any should prefer online USB, got %+v", any)
	}

	usb := SelectTarget(devs, "usb")
	if usb.Serial != usbSerial || !usb.Online {
		t.Errorf("usb filter picked %+v", usb)
	}

	wifi := SelectTarget(devs, "wifi")
	if wifi.Serial != wifiEndpoint || wifi.Transport != "wifi" || !wifi.Online {
		t.Errorf("wifi filter picked %+v", wifi)
	}

	// USB filter with only an offline Wi-Fi endpoint yields an empty snapshot.
	offlineWifi := []adb.Device{{Serial: wifiEndpoint, State: "offline", Transport: "wifi"}}
	usbOnly := SelectTarget(offlineWifi, "usb")
	if usbOnly.Serial != "" || usbOnly.Online {
		t.Errorf("usb filter should find nothing, got %+v", usbOnly)
	}

	// Offline target is still reported (with state) so wait events can name it.
	wifiOffline := SelectTarget(offlineWifi, "wifi")
	if wifiOffline.Online || wifiOffline.State != "offline" || wifiOffline.Serial != wifiEndpoint {
		t.Errorf("wifi offline snapshot wrong: %+v", wifiOffline)
	}

	if got := SelectTarget(nil, "any"); got.Serial != "" || got.Online {
		t.Errorf("empty device list should yield zero snapshot, got %+v", got)
	}
}
