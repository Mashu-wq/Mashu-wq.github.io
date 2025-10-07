// package main

// import (
// 	"crypto/sha256"
// 	"encoding/hex"
// 	"fmt"
// 	"strconv"
// 	"time"
// )

// // Block represents a single block in the blockchain
// type Block struct {
// 	Index        int    // Position in the chain
// 	Timestamp    string // When the block was created
// 	Data         string // The data stored in this block
// 	PreviousHash string // Hash of the previous block
// 	Hash         string // Hash of this block
// }

// // calculateHash generates the hash for a block
// func calculateHash(block Block) string {
// 	record := strconv.Itoa(block.Index) + block.Timestamp + block.Data + block.PreviousHash
// 	hash := sha256.New()
// 	hash.Write([]byte(record))
// 	hashed := hash.Sum(nil)
// 	return hex.EncodeToString(hashed)
// }

// // createBlock creates a new block
// func createBlock(prevBlock Block, data string) Block {
// 	newBlock := Block{
// 		Index:        prevBlock.Index + 1,
// 		Timestamp:    time.Now().String(),
// 		Data:         data,
// 		PreviousHash: prevBlock.Hash,
// 	}
// 	newBlock.Hash = calculateHash(newBlock)
// 	return newBlock
// }

// // createGenesisBlock creates the first block in the chain
// func createGenesisBlock() Block {
// 	genesisBlock := Block{
// 		Index:        0,
// 		Timestamp:    time.Now().String(),
// 		Data:         "Genesis Block - The Beginning of GoChain",
// 		PreviousHash: "0",
// 	}
// 	genesisBlock.Hash = calculateHash(genesisBlock)
// 	return genesisBlock
// }

// // isBlockValid checks if a block is valid
// func isBlockValid(newBlock, prevBlock Block) bool {
// 	if prevBlock.Index+1 != newBlock.Index {
// 		return false
// 	}
// 	if prevBlock.Hash != newBlock.PreviousHash {
// 		return false
// 	}
// 	if calculateHash(newBlock) != newBlock.Hash {
// 		return false
// 	}
// 	return true
// }

// // Blockchain is a series of validated Blocks
// var Blockchain []Block

// func main() {
// 	// Create genesis block
// 	genesisBlock := createGenesisBlock()
// 	Blockchain = append(Blockchain, genesisBlock)
	
// 	fmt.Println("🚀 GoChain Phase 1: Basic Blockchain")
// 	fmt.Println("=====================================\n")
	
// 	// Add some blocks
// 	block1 := createBlock(Blockchain[len(Blockchain)-1], "First transaction: Alice sends 10 coins to Bob")
// 	if isBlockValid(block1, Blockchain[len(Blockchain)-1]) {
// 		Blockchain = append(Blockchain, block1)
// 		fmt.Println("✅ Block 1 added successfully")
// 	}
	
// 	block2 := createBlock(Blockchain[len(Blockchain)-1], "Second transaction: Bob sends 5 coins to Charlie")
// 	if isBlockValid(block2, Blockchain[len(Blockchain)-1]) {
// 		Blockchain = append(Blockchain, block2)
// 		fmt.Println("✅ Block 2 added successfully")
// 	}
	
// 	block3 := createBlock(Blockchain[len(Blockchain)-1], "Third transaction: Charlie sends 3 coins to Alice")
// 	if isBlockValid(block3, Blockchain[len(Blockchain)-1]) {
// 		Blockchain = append(Blockchain, block3)
// 		fmt.Println("✅ Block 3 added successfully")
// 	}
	
// 	// Display the blockchain
// 	fmt.Println("\n📊 Current Blockchain State:")
// 	fmt.Println("============================")
// 	for _, block := range Blockchain {
// 		fmt.Printf("\nBlock #%d\n", block.Index)
// 		fmt.Printf("  Timestamp: %s\n", block.Timestamp)
// 		fmt.Printf("  Data: %s\n", block.Data)
// 		fmt.Printf("  Previous Hash: %s\n", block.PreviousHash)
// 		fmt.Printf("  Hash: %s\n", block.Hash)
// 		fmt.Println("  " + string('─'))
// 	}
	
// 	// Test blockchain integrity
// 	fmt.Println("\n🔍 Validating Blockchain Integrity:")
// 	fmt.Println("===================================")
// 	for i := 1; i < len(Blockchain); i++ {
// 		if isBlockValid(Blockchain[i], Blockchain[i-1]) {
// 			fmt.Printf("✅ Block #%d is valid\n", i)
// 		} else {
// 			fmt.Printf("❌ Block #%d is INVALID!\n", i)
// 		}
// 	}
// }