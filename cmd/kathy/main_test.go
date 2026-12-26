package main

import (
	"net"
	"testing"
)

func TestDemoAddress(t *testing.T) {
	if addr, err := demoAddress(""); err != nil || addr != "127.0.0.1:8098" {
		t.Fatal(addr, err)
	}
	synthetic := net.IPv4(10, 0, 0, 1).String()
	if addr, err := demoAddress(synthetic); err != nil || addr != synthetic+":8098" {
		t.Fatal(addr, err)
	}
	for _, input := range []string{"0.0.0.0", "::", "localhost", "192.0.2.1", ":", "::ffff:192.0.2.1"} {
		if _, err := demoAddress(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
