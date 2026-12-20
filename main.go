package main

import (
	"fmt"
	"os"
)


type Record struct {
    Offset int64
    Size   int64
}
func main() {
	
	
		file, err := os.Create("ankittesting.txt")
		if err != nil {
			fmt.Println("Error creating file:", err)
			return
		}

		defer file.Close()
      
keys := []string{
    "golang",
    "developer",
    "science",
}

values := []string{
    "programming",
    "computer",
    "technology",
}
	  
	




keyDir := make(map[string]Record)
var offset int64 = 0
for i := range keys {
	encoded_entry := EncodeEntry(keys[i], values[i])

	
	
	n, err := file.Write(encoded_entry)		
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return 
	}	

	if n != len(encoded_entry) {
    fmt.Println("Incomplete write")
    return
}

keyDir[keys[i]] = Record{Offset: offset, Size:  int64(n)}

	
	
	offset += int64(n)
}


// encoded_entry := EncodeEntry(str[0], str[1])
// a,err := file.Write(encoded_entry)
// if err != nil {
// 	fmt.Println("Error writing to file:", err)
// 	return
	
// }

// first read the read the file, then i will pas it for decoding
// readBuffer := make([]byte, a)
// _, err = file.ReadAt(readBuffer, 0)
// if err != nil {
// 	fmt.Println("Error reading from file:", err)
// 	return
// }			

// decodedKey, decodedValue, err := DecodeEntry(readBuffer)
// if err != nil {
// 	fmt.Println("Error decoding entry:", err)
// 	return
// }

// fmt.Println("Decoded Key:", decodedKey)
// fmt.Println("Decoded Value:", decodedValue)
// fmt.Println("encoded Value:", encoded_entry)
// fmt.Println("encoded key:", decodedValue)

// fmt.Println("Written bytes:", a)
var record_to_read string
fmt.Println("Record to read:", record_to_read)
fmt.Scan(&record_to_read)
var result, erroris = getFunction(record_to_read, keyDir, file)
if erroris != nil {
    fmt.Println("Error:", erroris)
} else {
    fmt.Println( result)
}
}