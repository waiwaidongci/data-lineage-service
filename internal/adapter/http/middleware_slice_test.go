package httpadapter

import "testing"

func TestRequestIDPrefixesIndependentCopy(t *testing.T) {
	a := RequestIDPrefixes()
	a[0] = "mutated"
	b := RequestIDPrefixes()
	if b[0] == "mutated" {
		t.Fatal("RequestIDPrefixes returned the shared slice")
	}
}

func TestRequestIDPrefixesFirstIndependentCopy(t *testing.T) {
	a := RequestIDPrefixesFirst(2)
	a[0] = "mutated"
	b := RequestIDPrefixesFirst(2)
	if b[0] == "mutated" {
		t.Fatal("RequestIDPrefixesFirst returned the shared slice")
	}
}
