package pools

import (
	"strings"
	"sync"
)

var BuilderPool = &builderPool{
	pool: sync.Pool{
		New: func() any {
			return &strings.Builder{}
		},
	},
}

type builderPool struct {
	pool sync.Pool
}

func (q *builderPool) Get() *strings.Builder {
	return q.pool.Get().(*strings.Builder)
}

func (q *builderPool) Put(builder *strings.Builder) {
	q.pool.Put(builder)
}
