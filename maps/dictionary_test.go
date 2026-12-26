package main

import (
	"errors"
	"testing"
)

func TestSearch(t *testing.T) {
	d := Dictionary{"test": "this is just a test"}

	t.Run("known word", func(t *testing.T) {
		got, _ := d.Search("test")
		assertString(t, got, "this is just a test")
	})
	t.Run("unknown word", func(t *testing.T) {
		_, got := d.Search("unknown")
		if got == nil {
			t.Fatal("expected to get an error.")
		}
		assertError(t, got, ErrNotFound)
	})
}

func TestAdd(t *testing.T) {
	t.Run("new word", func(t *testing.T) {
		d := Dictionary{}
		key := "test"
		value := "this is just a test"
		err := d.Add(key, value)

		assertError(t, err, nil)
		assertValue(t, d, key, value)
	})

	t.Run("existing word", func(t *testing.T) {
		key := "test"
		value := "this is just a test"
		d := Dictionary{key: value}
		err := d.Add(key, "new test")

		assertError(t, err, ErrWordExists)
		assertValue(t, d, key, value)
	})
}

func TestUpdate(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		key := "test"
		value := "this is just a test"
		d := Dictionary{key: value}
		newValue := "new value"

		err := d.Update(key, newValue)
		assertError(t, err, nil)
		assertValue(t, d, key, newValue)
	})
	t.Run("new word", func(t *testing.T) {
		key := "test"
		value := "this is just a test"
		d := Dictionary{}
		err := d.Update(key, value)
		assertError(t, err, ErrWordDoesNotExist)
	})
}

func TestDelete(t *testing.T) {
	key := "test"
	d := Dictionary{key: "test value"}

	d.Delete(key)
	_, err := d.Search(key)
	assertError(t, err, ErrNotFound)
}

func assertString(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("got %q want %q given, %q", got, want, "test")
	}
}

func assertError(t testing.TB, got, want error) {
	t.Helper()

	if !errors.Is(got, want) {
		t.Errorf("got error %q want %q", got, want)
	}
}

func assertValue(t testing.TB, d Dictionary, key, value string) {
	t.Helper()

	got, err := d.Search(key)
	if err != nil {
		t.Fatal("should find added key:", err)
	}
	assertString(t, got, value)
}
