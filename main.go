package main

import (
	"fmt"
	"os"
)



func main() {
	
		// now the step one i am doing right now is to write a program to create file, actualyy not the step one, i am just writing a program ti create a file 
  
         ///////////////////////////////////////////////////////////////////////////////
		///////////////////////// here we are creating the file ///////////////////////
		file, err := os.Create("ankittesting.txt")
		if err != nil {
			fmt.Println("Error creating file:", err)
			return
		}

		defer file.Close()
      /////////////////////////////////////////////////////////////////////////////////
      ///////////////////////// end of here we are writing to the file ///////////////////////

	  // first we will create a string array and then we will write it to the file

// 	  str := []string{
	
// 	"golang",
// 	"programming",
// 	"developer",
// 	"computer",
// 	"science",
// 	"technology",
// 	"software",
// 	"hardware",
// 	"database",
// 	"network",
// 	"server",
// 	"client",
// 	"frontend",
// 	"backend",
// 	"javascript",
// 	"typescript",
// 	"python",
// 	"rust",
// 	"java",
// 	"cplusplus",
// 	"memory",
// 	"storage",
// 	"pointer",
// 	"variable",
// 	"function",
// 	"structure",
// 	"interface",
// 	"package",
// 	"module",
// 	"compiler",
// 	"runtime",
// 	"concurrency",
// 	"goroutine",
// 	"channel",
// 	"filesystem",
// 	"directory",
// 	"document",
// 	"application",
// 	"execution",
// }



// now we are here adding some dummy key and value pair data 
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
	  
	// offsets:= make([]int64, len(str))
	// size:= make([]int64, len(str))
	// var offset int64 
	// for i,s:= range str{
    //    offsets[i] = offset
	   
	//    n,err:= file.WriteString(s)
	//    size[i] = int64(n)
	//    if err != nil {
	// 	   fmt.Println("Error writing to file:", err)
	// 	   return
	//    }
	//    offset += int64(n)
	// }


	//////////////////////////// now we will read the file and print the content of the file ///////////////////////
// 	order := []int{2, 0, 1}

// for _, idx := range order {
//     buffer := make([]byte, size[idx])

//     n, err := file.ReadAt(buffer, offsets[idx])
//     if err != nil {
//         fmt.Println("Error reading from file:", err)
//         return
//     }

//     fmt.Println("Read bytes:", n)
//     fmt.Println("Content:", string(buffer[:n]))
// }

offsets := make([]int64, len(keys))
sizes := make([]int64, len(keys))

var offset int64 = 0
for i := range keys {
	encoded_entry := EncodeEntry(keys[i], values[i])

	offsets[i] = offset
	n, err := file.Write(encoded_entry)		

	if err != nil {
		fmt.Println("Error writing to file:", err)
		return 
	}	
	
	sizes[i] = int64(n)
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






order := []int{2, 0, 1}

for _, idx := range order {
    buffer := make([]byte, sizes[idx])

    n, err := file.ReadAt(buffer, offsets[idx])
    if err != nil {
        fmt.Println("Error reading from file:", err)
        return
    }

    key, value, err := DecodeEntry(buffer[:n])
    if err != nil {
        fmt.Println("Error decoding entry:", err)
        return
    }

    fmt.Println("Key:", key)
    fmt.Println("Value:", value)
}
}