package dextools

import (
	"testing"
	"time"
)

var interval = 5 * time.Second
var tester = NewCache(interval)

func TestCache(t *testing.T) {
	tester = NewCache(interval)
	key := "test"
	value := []byte("value")

	tester.Add(key, value)

	got, ok := tester.Get(key)
	if !ok {
		t.Fatalf("expected key %s to be in cache", key)
	}
	if string(got) != string(value) {
		t.Fatalf("expected value %s, got %s", value, got)
	}
}

func TestFailedGet(t *testing.T) {
	key := "missing"

	got, ok := tester.Get(key)
	if ok {
		t.Fatalf("expected key %s to be missing, got value %s", key, got)
	}
}

func TestReplaceKey(t *testing.T) {
	key := "test"
	value := []byte("value")
	newValue := []byte("newValue")

	tester.Add(key, value)
	tester.Add(key, newValue)

	got, ok := tester.Get(key)
	if !ok {
		t.Fatalf("expected key %s to be in cache", key)
	}
	if string(got) != string(newValue) {
		t.Fatalf("expected value %s, got %s", newValue, got)
	}
}

func TestDelete(t *testing.T) {
	key := "test"
	value := []byte("value")

	tester.Add(key, value)
	tester.Delete(key)

	got, ok := tester.Get(key)
	if ok {
		t.Fatalf("expected key %s to be deleted, got value %s", key, got)
	}
}

func TestNotExpired(t *testing.T) {
	key := "notExpired"
	value := []byte("value")

	tester.Add(key, value)
	time.Sleep(interval - 1*time.Second)

	got, ok := tester.Get(key)
	if !ok {
		t.Fatalf("expected key %s to be in cache", key)
	}
	if string(got) != string(value) {
		t.Fatalf("expected value %s, got %s", value, got)
	}
}
func TestTimeout(t *testing.T) {
	key := "timeout"
	value := []byte("value")

	tester.Add(key, value)
	time.Sleep(interval + 1*time.Second)

	got, ok := tester.Get(key)
	if ok {
		t.Fatalf("expected key %s to be expired, got value %s", key, got)
	}
}
