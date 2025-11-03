package cache

type CacheItem = interface{}

type Cache struct {
	data map[string]CacheItem
}

func New() *Cache {
	return &Cache{
		data: make(map[string]CacheItem),
	}
}

func (c *Cache) Set(key string, value CacheItem) {
	c.data[key] = value
}

func (c *Cache) Get(key string) CacheItem {
	return c.data[key]
}

func (c *Cache) Delete(key string) {
	delete(c.data, key)
}
