package memcached

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/betobrandaojr/cat-memcached-manager/internal/config"

	"github.com/bradfitz/gomemcache/memcache"
)

// Client wraps the memcache client and adds helper methods
type Client struct {
	*memcache.Client
	server     string
	config     *config.Config
	cache      []string
	cacheTime  time.Time
	cacheMutex sync.RWMutex
}

// Item represents a memcached item with metadata
type Item struct {
	Key        string      `json:"key"`
	Value      interface{} `json:"value"`
	Flags      uint32      `json:"flags"`
	Expiration int32       `json:"expiration"`
}

// NewClient creates a new memcached client
func NewClient(server string, cfg *config.Config) (*Client, error) {
	// Validate connection first by trying to dial
	address := server
	// if !strings.Contains(address, ":") {
	// 	address = address + ":11211"
	// }

	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to dial server: %v", err)
	}
	conn.Close()

	mc := memcache.New(server)
	// Set a shorter timeout for the client operations
	mc.Timeout = 2 * time.Second

	if err := mc.Ping(); err != nil {
		return nil, err
	}
	return &Client{
		Client: mc,
		server: server,
		config: cfg,
	}, nil
}

// InvalidateCache clears the internal key cache
func (c *Client) InvalidateCache() {
	c.cacheMutex.Lock()
	defer c.cacheMutex.Unlock()
	c.cache = nil
	c.cacheTime = time.Time{} // Reset time
}

// SetKey sets a key in memcached
func (c *Client) SetKey(key string, value interface{}, expiration int32) error {
	jsonVal, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %v", err)
	}

	// Invalidate cache after setting a key
	c.InvalidateCache()

	return c.Set(&memcache.Item{
		Key:        key,
		Value:      jsonVal,
		Expiration: expiration,
	})
}

// GetKey retrieves a key from memcached
func (c *Client) GetKey(key string) (*Item, error) {
	item, err := c.Get(key)
	if err != nil {
		return nil, err
	}

	var val interface{}
	// Try to unmarshal as JSON, if fails, return as string
	if err := json.Unmarshal(item.Value, &val); err != nil {
		val = string(item.Value)
	}

	return &Item{
		Key:        item.Key,
		Value:      val,
		Flags:      item.Flags,
		Expiration: item.Expiration,
	}, nil
}

// DeleteKey deletes a key from memcached
func (c *Client) DeleteKey(key string) error {
	// Invalidate cache after deleting a key
	c.InvalidateCache()
	return c.Delete(key)
}

// ListKeys attempts to list keys from the server
// Note: This is a best-effort implementation using "stats items" and "stats cachedump"
// It might not work on all memcached configurations (e.g. AWS ElastiCache often blocks these commands)
func (c *Client) ListKeys(pattern string, limit int, offset int) ([]*Item, int, error) {
	var allKeys []string

	// Check Cache
	c.cacheMutex.RLock()
	isValid := time.Since(c.cacheTime) < time.Duration(c.config.CacheTTLSeconds)*time.Second
	if isValid && c.cache != nil {
		allKeys = make([]string, len(c.cache))
		copy(allKeys, c.cache)
		c.cacheMutex.RUnlock()
	} else {
		c.cacheMutex.RUnlock()

		// Cache Miss or Expired: Fetch from Memcached
		// We need a direct connection for stats commands
		conn, err := net.DialTimeout("tcp", c.server, time.Second*5) // Increased timeout for heavy loads
		if err != nil {
			return nil, 0, err
		}
		defer conn.Close()

		// 1. Use lru_crawler metadump all (more reliable than cachedump)
		// This requires 'lru_crawler' to be enabled on the server, ensuring we see ALL keys.
		// Note: The debug check confirmed this command works on the user's instance.
		fmt.Fprintf(conn, "lru_crawler metadump all\r\n")
		scanner := bufio.NewScanner(conn)

		maxKeys := c.config.CachedumpLimit

		for scanner.Scan() {
			line := scanner.Text()
			if line == "END" {
				break
			}
			if line == "ERROR" || strings.HasPrefix(line, "CLIENT_ERROR") {
				// Fallback or log error? For now, we return partial results if any
				break
			}

			// Output format example: key=shoe:0001 exp=1739818816 ...
			parts := strings.Split(line, " ")
			for _, part := range parts {
				if strings.HasPrefix(part, "key=") {
					rawKey := strings.TrimPrefix(part, "key=")
					key, err := url.QueryUnescape(rawKey)
					if err != nil {
						// Fallback to raw key if unescape fails
						key = rawKey
					}
					allKeys = append(allKeys, key)
				}
			}

			if maxKeys > 0 && len(allKeys) >= maxKeys {
				break
			}
		}

		// Sort keys for consistent pagination
		sort.Strings(allKeys)

		// Update Cache
		c.cacheMutex.Lock()
		c.cache = allKeys
		c.cacheTime = time.Now()
		c.cacheMutex.Unlock()
	}

	// Filtering by pattern (search)
	// We do this AFTER fetching all keys (or from cache) because pattern might change
	// optimization: if pattern is empty, skip this loop
	filteredKeys := allKeys
	if pattern != "" {
		filteredKeys = []string{}
		for _, key := range allKeys {
			if strings.Contains(key, pattern) {
				filteredKeys = append(filteredKeys, key)
			}
		}
	}

	total := len(filteredKeys)
	start := offset
	end := offset + limit

	if start >= total {
		return []*Item{}, total, nil
	}
	if end > total {
		end = total
	}

	pagedKeys := filteredKeys[start:end]
	var items []*Item

	// Fetch values for paged keys
	// This could be optimized with MultiGet, but we'll do simple Get for now or MultiGet if list is small
	// Converting pagedKeys to []string for GetMulti
	if len(pagedKeys) > 0 {
		memItems, err := c.GetMulti(pagedKeys)
		if err != nil {
			// If MultiGet fails, we can still return keys with null values or empty
			// But creating Item structs from the keys
			for _, key := range pagedKeys {
				items = append(items, &Item{Key: key})
			}
			return items, total, nil
		}

		for _, key := range pagedKeys {
			if item, ok := memItems[key]; ok {
				var val interface{}
				if err := json.Unmarshal(item.Value, &val); err != nil {
					val = string(item.Value)
				}
				items = append(items, &Item{
					Key:        item.Key,
					Value:      val,
					Flags:      item.Flags,
					Expiration: item.Expiration,
				})
			} else {
				// Item might have expired between listing and fetching
				items = append(items, &Item{Key: key, Value: nil})
			}
		}
	}

	return items, total, nil
}
