package config

import "testing"

func TestPartialPortsKeepOtherSettings(t *testing.T) {
	old := instance
	defer func() { instance = old }()
	instance = Config{Port: Port{Http: 8080}, Proto: "https", Stun: "custom"}
	checkDefaultValue()
	if instance.Port.Http != 8080 || instance.Port.Https != 443 || instance.Proto != "https" || instance.Stun != "custom" {
		t.Fatal("defaulting the HTTPS port changed other settings")
	}
}
