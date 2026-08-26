package domain

import "testing"

func TestRegisterCodeInitializesMap(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RegisterCode panicked: %v", r)
		}
	}()
	RegisterCode("not_found")
}

func TestRegisterNameInitializesMap(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RegisterName panicked: %v", r)
		}
	}()
	RegisterName("conflict")
}
