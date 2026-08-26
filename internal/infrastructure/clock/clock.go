package clock

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync/atomic"
	"time"
)

type Real struct{}

func (Real) Now() time.Time { return time.Now().UTC() }

type IDs struct{ seq uint64 }

func (i *IDs) NewID(prefix string) string {
	n := atomic.AddUint64(&i.seq, 1)
	b := make([]byte, 6)
	if _, e := rand.Read(b); e != nil {
		return fmt.Sprintf("%s-%d", prefix, n)
	}
	return fmt.Sprintf("%s-%d-%s", prefix, n, hex.EncodeToString(b))
}
