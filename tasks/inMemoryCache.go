package tasks

import (
	"fmt"
	"hash/fnv"
	"sync"
)

func hasher(k string) int {
	sha := fnv.New32a()
	_, _ = sha.Write([]byte(k))
	return int(sha.Sum32())
}

type Cache2 interface {
	Set(k string, v string)
	Get(k string) (string, bool)
}

type InMemoryCache struct {
	shards []Shard
}

func (c *InMemoryCache) Set(k string, v string) {
	shardId := hasher(k) % len(c.shards)
	fmt.Println("shardId===", shardId)
	c.shards[shardId].Set(k, v)
}

func (c *InMemoryCache) Get(k string) (string, bool) {
	shardId := hasher(k) % len(c.shards)
	data, ok := c.shards[shardId].Get(k)

	return data, ok
}

type Shard struct {
	data map[string]string
	m    sync.RWMutex
}

func (s *Shard) Set(k string, v string) {
	s.m.Lock()
	defer s.m.Unlock()
	s.data[k] = v
}

func (s *Shard) Get(k string) (string, bool) {
	s.m.RLock()
	defer s.m.RUnlock()
	val, ok := s.data[k]

	return val, ok
}

func NewInMemoryCache(numShard int) *InMemoryCache {
	shard := make([]Shard, 0, numShard)
	for i := 0; i < numShard; i++ {
		shard = append(shard, Shard{data: make(map[string]string)})
	}
	return &InMemoryCache{
		shards: shard,
	}
}

func main() {
	cache := NewInMemoryCache(10)
	cache.Set("foo", "bar")
	cache.Set("foo1", "bar")
	cache.Set("baz", "foo_baz")
	cache.Set("bar", "baz")
}
