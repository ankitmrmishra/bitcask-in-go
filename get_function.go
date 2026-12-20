package main

import (
	"os"
)

func getFunction( record_to_read string , keyDir map[string]Record, file *os.File) (string, error) {

/*
moved the logic for reading a record from the file into a separate function called getFunction. This function takes three parameters: record_to_read (the key of the record to read), keyDir (the map containing the records), and file (the file from which to read the data). The function returns a string and an error.
*/

record, exists := keyDir[record_to_read]
if !exists {
    
    return "record not found", nil
}

buffer := make([]byte, record.Size)

n, err := file.ReadAt(buffer, record.Offset)
if err != nil {
    
    return "error reading file", err
}

key, value, err := DecodeEntry(buffer[:n])
if err != nil {
  
    return "error decoding entry", err
}

return string("value:" + value + "\n" + "key:" + key), nil
}