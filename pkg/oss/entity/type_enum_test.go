package entity

import "testing"

func TestLocalStorageTypeIsRemoved(t *testing.T) {
	if _, err := ParseType("local"); err == nil {
		t.Fatal("local storage must not be a selectable OSS strategy")
	}
}
