package clock

import "testing"

func TestIDsRandomBytesIndependentCopy(t *testing.T) {
	ids := &IDs{}
	a := ids.RandomBytes()
	a[0] = 0xff
	b := ids.RandomBytes()
	if b[0] == 0xff {
		t.Fatal("RandomBytes returned the shared buffer")
	}
}

func TestIDsRandomBytesNIndependentCopy(t *testing.T) {
	ids := &IDs{}
	a := ids.RandomBytesN(3)
	a[0] = 0xff
	b := ids.RandomBytesN(3)
	if b[0] == 0xff {
		t.Fatal("RandomBytesN returned the shared buffer")
	}
}
