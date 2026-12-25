package main

import "testing"

func TestWindowsEngineSelfTests(t *testing.T) {
	if !RunSelfTests() {
		t.Fatal("RunSelfTests reported failure")
	}
}
