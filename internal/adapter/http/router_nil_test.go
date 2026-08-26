package httpadapter

import "testing"

func TestRegisterRouteInitializesMap(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RegisterRoute panicked: %v", r)
		}
	}()
	RegisterRoute("GET", "/healthz")
}

func TestRegisterPathInitializesMap(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RegisterPath panicked: %v", r)
		}
	}()
	RegisterPath("/readyz")
}
