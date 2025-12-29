package pokecache

import (
	"testing"
	"time"
)

func TestNewCache(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	if cache == nil {
		t.Fatal("NewCache returned nil")
	}
	if cache.entries == nil {
		t.Fatal("Cache entries map is nil")
	}
}

func TestCacheAdd(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	key := "test-key"
	data := []byte("test-data")

	cache.Add(key, data)

	// Verify data was added
	retrieved, found := cache.Get(key)
	if !found {
		t.Fatal("Expected to find key in cache after Add")
	}
	if string(retrieved) != string(data) {
		t.Errorf("Expected %q, got %q", string(data), string(retrieved))
	}
}

func TestCacheGet(t *testing.T) {
	cache := NewCache(5 * time.Minute)

	t.Run("existing key", func(t *testing.T) {
		key := "existing-key"
		data := []byte("existing-data")
		cache.Add(key, data)

		retrieved, found := cache.Get(key)
		if !found {
			t.Fatal("Expected to find existing key")
		}
		if string(retrieved) != string(data) {
			t.Errorf("Expected %q, got %q", string(data), string(retrieved))
		}
	})

	t.Run("non-existing key", func(t *testing.T) {
		_, found := cache.Get("non-existing-key")
		if found {
			t.Fatal("Expected not to find non-existing key")
		}
	})
}

func TestCacheConcurrentAccess(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	done := make(chan bool)

	// Concurrent writes
	go func() {
		for i := 0; i < 100; i++ {
			cache.Add("key1", []byte("data1"))
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 100; i++ {
			cache.Add("key2", []byte("data2"))
		}
		done <- true
	}()

	// Concurrent reads
	go func() {
		for i := 0; i < 100; i++ {
			cache.Get("key1")
			cache.Get("key2")
		}
		done <- true
	}()

	// Wait for all goroutines to complete
	for i := 0; i < 3; i++ {
		<-done
	}

	// Verify final state
	data1, found1 := cache.Get("key1")
	if !found1 || string(data1) != "data1" {
		t.Error("Concurrent access corrupted key1")
	}

	data2, found2 := cache.Get("key2")
	if !found2 || string(data2) != "data2" {
		t.Error("Concurrent access corrupted key2")
	}
}

func TestCacheReapLoop(t *testing.T) {
	interval := 50 * time.Millisecond
	cache := NewCache(interval)

	// Add an entry
	key := "expiring-key"
	data := []byte("expiring-data")
	cache.Add(key, data)

	// Verify it exists
	_, found := cache.Get(key)
	if !found {
		t.Fatal("Expected to find key immediately after adding")
	}

	// Wait for the entry to expire (slightly longer than interval)
	time.Sleep(interval + 10*time.Millisecond)

	// Verify it was reaped
	_, found = cache.Get(key)
	if found {
		t.Error("Expected key to be reaped after interval")
	}
}

func TestCacheReapLoopMultipleEntries(t *testing.T) {
	interval := 50 * time.Millisecond
	cache := NewCache(interval)

	// Add multiple entries
	cache.Add("key1", []byte("data1"))
	time.Sleep(10 * time.Millisecond) // Small delay
	cache.Add("key2", []byte("data2"))

	// Verify both exist
	_, found1 := cache.Get("key1")
	_, found2 := cache.Get("key2")
	if !found1 || !found2 {
		t.Fatal("Expected both keys to exist")
	}

	// Wait for first entry to expire
	time.Sleep(interval + 10*time.Millisecond)

	// First entry should be reaped, second should still exist
	_, found1 = cache.Get("key1")
	_, found2 = cache.Get("key2")
	if found1 {
		t.Error("Expected key1 to be reaped")
	}
	if !found2 {
		t.Error("Expected key2 to still exist")
	}
}

func TestCacheOverwrite(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	key := "overwrite-key"

	// Add initial data
	cache.Add(key, []byte("initial-data"))
	retrieved, _ := cache.Get(key)
	if string(retrieved) != "initial-data" {
		t.Errorf("Expected initial-data, got %q", string(retrieved))
	}

	// Overwrite with new data
	cache.Add(key, []byte("new-data"))
	retrieved, found := cache.Get(key)
	if !found {
		t.Fatal("Expected to find key after overwrite")
	}
	if string(retrieved) != "new-data" {
		t.Errorf("Expected new-data, got %q", string(retrieved))
	}
}
