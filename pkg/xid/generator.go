package xid

import (
	"math"
	"sync/atomic"
	"time"
)

const (
	// timestamp length in bits
	tsLen = 5 * 8
	// counter length in bits
	cntLen = 8
	// timestamp+counter length in bits
	suffixLen = tsLen + cntLen
)

type Generator struct {
	prefix uint64
	suffix uint64
}

// NewGenerator returns a new Generator.
func NewGenerator(memberID uint16, now time.Time) *Generator {
	prefix := uint64(memberID) << suffixLen
	unixMilli := uint64(now.UnixMilli())
	suffix := lowbit(unixMilli, tsLen) << cntLen
	return &Generator{
		prefix: prefix,
		suffix: suffix,
	}
}

// Next returns a new unique id.
func (g *Generator) Next() uint64 {
	suffix := atomic.AddUint64(&g.suffix, 1)
	id := g.prefix | lowbit(suffix, suffixLen)
	return id
}

// lowbit returns the n low bits of x.
func lowbit(x uint64, n uint) uint64 {
	return x & (math.MaxUint64 >> (64 - n))
}

// Default is a default Generator.
var Default = NewGenerator(privateIPToMemberId(), time.Now())

func New() uint64 {
	return Default.Next()
}

func NewInt64() int64 {
	return int64(New())
}
