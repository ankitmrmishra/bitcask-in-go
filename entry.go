package main

import (
	"encoding/binary"
	"fmt"
)

/*
the ecnodeEntry function is used to encode the key and value into bytes.

*/

func EncodeEntry(key string, value string) []byte {

	// here keySize and value size are the length of the key and value respectively. we will use these sizes to create a header for the entry.
	keySize := uint32(len(key))
	valueSize := uint32(len(value))

	header := make([]byte, 8)

	binary.LittleEndian.PutUint32(header[0:4], keySize)
	binary.LittleEndian.PutUint32(header[4:8], valueSize)

	entry := header
	entry = append(entry, []byte(key)...)
	entry = append(entry, []byte(value)...)

	return entry
}


func DecodeEntry(entry []byte) (string, string, error) {

    if len(entry) < 8 {
        return "", "", fmt.Errorf("invalid entry: header too short")
    }

    keySize := binary.LittleEndian.Uint32(entry[0:4])
    valueSize := binary.LittleEndian.Uint32(entry[4:8])

    totalSize := uint64(8) + uint64(keySize) + uint64(valueSize)

    if uint64(len(entry)) < totalSize {
        return "", "", fmt.Errorf("invalid entry: incomplete data")
    }

    key := string(entry[8 : 8+keySize])
    value := string(entry[8+keySize : totalSize])

    return key, value, nil
}