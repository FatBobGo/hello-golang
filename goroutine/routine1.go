package main

import (
	"crypto/sha256"
	"fmt"
	"time"
)

var characterSet = []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func RandomNumber(seed uint64) uint64 {
	seed ^= seed << 21
	seed ^= seed >> 35
	seed ^= seed << 4
	return seed
}

func RandomString(str []byte, offset int, seed uint64) uint64 {
	for i:= offset; i< len(str); i++{
		seed = RandomNumber(seed)
		str[i] = characterSet[seed % 62]
	}
	return seed
}

func Hash(data []byte, bits int) bool  {
	bs := sha256.Sum256(data)
	nbytes := bits / 8
	nbits := bits % 8
	idx := 0
	for ; idx < nbytes; idx++ {
		if bs[idx] != 0 {
			return false
		}
	}
	// if nbits > 0 {
	// 	mask := byte(0xFF << (8 - nbits))
	// 	if bs[idx] & mask != 0 {
	// 		return false
	// 	}
	// }
	// return true
	fmt.Println(bs[idx] >> (8 - nbits)) 
	return (bs[idx] >> (8 - nbits)) == 0
}

func pow(prefix string, bigLength int)  {
	start := time.Now()

	totalHashedProcessed := 0
	seed := uint64(time.Now().Local().UnixNano())
	randomBytes := make([]byte, 20) // x00
	randomBytes = append([]byte(prefix), randomBytes...) // add 20 x00 after the prefix

	for {
		totalHashedProcessed++
		seed = RandomString(randomBytes, len(prefix), seed)
		if Hash(randomBytes, bigLength) {
			fmt.Printf("Found: %s\n", string(randomBytes))
			fmt.Printf("Hash: %x\n", sha256.Sum256(randomBytes))
			break
		}
		// if totalHashedProcessed % 1000000 == 0 {
		// 	fmt.Printf("Tried %d million, last: %s\n", totalHashedProcessed / 1000000, string(randomBytes))
		// }
	}

	end:= time.Now()
	fmt.Printf("Total hashed processed: %d, time used: %s\n", totalHashedProcessed, end.Sub(start).String())
	fmt.Printf("processed/sec: %s\n", fmt.Sprintf("%.2f", float64(totalHashedProcessed) / end.Sub(start).Seconds()))
	
}
func main()  {
	// msg := []byte("0000hello")
	// fmt.Println(Hash(msg, 2))
	// fmt.Println(RandomNumber(1))
	// fmt.Println(RandomNumber(10))
	// fmt.Println(RandomString(msg, 4, 12345))
	pow("Tanmay Bakshi + Baheer Kamal", 24)
}
