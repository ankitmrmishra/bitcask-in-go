package main

import "testing"

func TestEncodeDecodeEntry(t *testing.T) {

    originalKey := "name"
    originalValue := "Ankit"

    encoded := EncodeEntry(originalKey, originalValue)

    decodedKey, decodedValue, err := DecodeEntry(encoded)

    if err != nil {
        t.Fatal(err)
    }

    if decodedKey != originalKey {
        t.Errorf("expected %s, got %s", originalKey, decodedKey)
    }

    if decodedValue != originalValue {
        t.Errorf("expected %s, got %s", originalValue, decodedValue)
    }
}