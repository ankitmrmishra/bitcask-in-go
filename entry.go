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

	/*
	here header is a byte slice of length 8. The first 4 bytes will store the size of the key, and the next 4 bytes will store the size of the value. We use binary.LittleEndian.PutUint32 to write the sizes into the header in little-endian format. This means that the least significant byte is stored first, which is a common way to represent multi-byte values in binary data.

	little endian means that the least significant byte (LSB) is stored first, followed by the more significant bytes.
	
	*/

	header := make([]byte, 8)

	binary.LittleEndian.PutUint32(header[0:4], keySize)
	binary.LittleEndian.PutUint32(header[4:8], valueSize)


	/* []byte(key) converts the key string into a slice of raw bytes. FOR example, if the key is "golang", []byte(key) will produce a byte slice containing the ASCII values of each character in the string: [103 111 108 97 110 103]. Similarly, []byte(value) converts the value string into a slice of raw bytes.


	so here the entry:= header creates a new byte slice called entry and initializes it with the contents of the header. Then, the append function is used to concatenate the byte representation of the key and value to the entry slice. The final result is a single byte slice that contains the header followed by the key and value data. 
	important point to note here is that the entry is not another copy of the header, but rather a new slice that starts with the contents of the header and then appends the key and value data to it. This is an efficient way to construct the final byte representation of the entry without creating unnecessary copies of the data.
	
	*/
	
	entry := header
	entry = append(entry, []byte(key)...)
	entry = append(entry, []byte(value)...)

	return entry
}


func DecodeEntry(entry []byte) (string, string, error) {

	// here entry is being passed as a byte slice, which is the encoded representation of the key-value pair. The function will decode this byte slice back into the original key and value strings. so first we will check if the entry is valid by checking if the length of the entry is less than 8 bytes. If it is, we return an error indicating that the entry is invalid because it doesn't contain enough data for the header.

    if len(entry) < 8 {
        return "", "", fmt.Errorf("invalid entry: header too short")
    }
/*
the next step is to extract the sizes of the key and value from the header. We use binary.LittleEndian.Uint32 to read the first 4 bytes of the entry as the key size and the next 4 bytes as the value size. This allows us to determine how many bytes to read for the key and value data. the total size of the entry is calculated by adding the sizes of the header (8 bytes), the key, and the value. We then check if the length of the entry is less than the total size. If it is, we return an error indicating that the entry is invalid because it doesn't contain enough data for the key and value.
*/
    keySize := binary.LittleEndian.Uint32(entry[0:4])
    valueSize := binary.LittleEndian.Uint32(entry[4:8])

    totalSize := uint64(8) + uint64(keySize) + uint64(valueSize)

    if uint64(len(entry)) < totalSize {
        return "", "", fmt.Errorf("invalid entry: incomplete data")
    }
/*
finally, we extract the key and value from the entry byte slice using slicing. The key is extracted from the bytes immediately following the header (from index 8 to 8 + keySize), and the value is extracted from the bytes following the key (from index 8 + keySize to totalSize). We convert these byte slices back into strings and return them along with a nil error, indicating successful decoding.
*/
    key := string(entry[8 : 8+keySize])
    value := string(entry[8+keySize : totalSize])

    return key, value, nil
}