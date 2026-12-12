package mdp

import (
	"encoding/json"
	"testing"
)

func TestWifiXPassword(t *testing.T) {
	got, err := WifiXPassword(
		"supersecret",
		"mss315",
		"0123456789abcdef0123456789abcdef",
		"48:e1:e9:12:34:56",
	)
	if err != nil {
		t.Fatal(err)
	}
	want := "MHM782T8Uay1Si4260RdcA=="
	if got != want {
		t.Errorf("WifiXPassword() = %q, want %q", got, want)
	}
}

func TestSetWifiConfig_ExcludesSignal(t *testing.T) {
	p, err := SetWifiConfig(&WifiNetwork{
		SSID:       "test SSID",
		BSSID:      "2c-6e-a4-55-c6-47",
		Signal:     100,
		Channel:    3,
		Encryption: 6,
		Cipher:     3,
		Password:   "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]map[string]interface{}
	if err := json.Unmarshal(p.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	wifi := payload["wifi"]
	if _, ok := wifi["signal"]; ok {
		t.Error("wifi payload must not include signal")
	}
	if wifi["bssid"] != "2c-6e-a4-55-c6-47" {
		t.Errorf("bssid = %v", wifi["bssid"])
	}
	if wifi["ssid"] != "dGVzdCBTU0lE" {
		t.Errorf("ssid = %v", wifi["ssid"])
	}
	if wifi["password"] != "dGVzdA==" {
		t.Errorf("password = %v", wifi["password"])
	}
}

func TestSetWifiXConfig(t *testing.T) {
	p, err := SetWifiXConfig("test SSID", "MHM782T8Uay1Si4260RdcA==")
	if err != nil {
		t.Fatal(err)
	}
	if p.Header.Namespace != Ability_ConfigWifiX {
		t.Errorf("namespace = %q", p.Header.Namespace)
	}
	var payload map[string]map[string]interface{}
	if err := json.Unmarshal(p.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	wifi := payload["wifi"]
	if len(wifi) != 2 {
		t.Errorf("unexpected wifi fields: %v", wifi)
	}
	if wifi["ssid"] != "dGVzdCBTU0lE" {
		t.Errorf("ssid = %v", wifi["ssid"])
	}
	if wifi["password"] != "MHM782T8Uay1Si4260RdcA==" {
		t.Errorf("password = %v", wifi["password"])
	}
}
