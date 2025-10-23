package main

import "testing"

func TestHello(t *testing.T) {
	t.Run("saying hello to people", func(t *testing.T) {
		got := Hello("Devid", "")
		want := "Hello, Devid"
		assertCorrectMessage(t, got, want)
	})
	t.Run("say 'Hello, world!' when an empty string is supplied", func(t *testing.T) {
		got := Hello("", "")
		want := "Hello, world!"
		assertCorrectMessage(t, got, want)
	})

	t.Run("in Spanish", func(t *testing.T) {
		got := Hello("Edoric", "Spanish")
		want := "Hola, Edoric"
		assertCorrectMessage(t, got, want)
	})
	t.Run("in Franch", func(t *testing.T) {
		got := Hello("Testing", "Franch")
		want := "Bonjour, Testing"
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string) {

	// this is for telling the test suits that this is a helper method
	//
	// when it failes, theline nubmer will be send back to the function

	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)

	}
}
