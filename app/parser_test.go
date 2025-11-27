package main

import (
	"reflect"
	"testing"
)

func TestParser(t *testing.T) {
	got := argParser("echo 'hello from' the")
	want := []string{"echo", "hello from", "the"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v; want %v", got, want)
	}

	got = argParser("'hello''world'")
	want = []string{"helloworld"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v; want %v", got, want)
	}
}
