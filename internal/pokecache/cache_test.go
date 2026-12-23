package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	tests := map[string]struct {
		key string
		val []byte
	}{
		"lookup":      {key: "randomURL", val: []byte("test")},
		"empty value": {key: "https://pokeapi.co/api/v2/location-area", val: []byte("test")},
		"empty key":   {key: "", val: nil},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			cache := NewCache(10 * time.Second)
			cache.Add(tc.key, tc.val)
			mapVal, ok := cache.Get(tc.key)
			if !ok {
				t.Fatalf("key %q not found", tc.key)
			}
			if !bytes.Equal(tc.val, mapVal) {
				t.Fatalf("expected %q, got %q", tc.val, mapVal)
			}
		})
	}
}

func TestGetMissingKey(t *testing.T) {
	cache := NewCache(10 * time.Second)

	val, ok := cache.Get("https://pokeapi.co/api/v2/location-area/test1")

	if ok || val != nil {
		t.Fatalf("expected missing key, got ok=%v val=%q", ok, val)
	}
}

func TestGetDifferentKey(t *testing.T) {
	cache := NewCache(10 * time.Second)

	cache.Add("urltestdifferentkey", []byte("hello, world!"))

	val, ok := cache.Get("urltestslightlydifferentkey")

	if ok || val != nil {
		t.Fatalf("expected missing key, got ok=%v val=%q", ok, val)
	}
}

func TestReapLoop(t *testing.T) {
	const interval = 5 * time.Millisecond
	cache := NewCache(interval)

	cache.Add("exampleURL", []byte("hello, world!"))

	if _, ok := cache.Get("exampleURL"); !ok {
		t.Fatal("expected value to exist")
	}

	time.Sleep(5 * interval)

	if _, ok := cache.Get("exampleURL"); ok {
		t.Fatal("expected key to be reaped")
	}

}

func TestReapLoopNewEntry(t *testing.T) {
	const interval = 100 * time.Millisecond
	cache := NewCache(interval)

	cache.Add("oldexampleURL", []byte("oldexample"))
	time.Sleep(3 * interval)

	cache.Add("newexampleURL", []byte("newexample"))
	time.Sleep(interval / 2)

	if _, ok := cache.Get("oldexampleURL"); ok {
		t.Fatal("expected old entry to be deleted")
	}

	if _, ok := cache.Get("newexampleURL"); !ok {
		t.Fatal("expected new key entry to survive")
	}

}
