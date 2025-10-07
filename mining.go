// package main

// import (
// 	"crypto/sha256"
// 	"encoding/hex"
// 	"fmt"
// 	"strconv"
// 	"strings"
// 	"time"
// )

// // Block with Proof-of-Work
// type Block struct {
// 	Index        int
// 	Timestamp    string
// 	Data         string
// 	PreviousHash string
// 	Hash         string
// 	Nonce        int    // The magic number that makes hash valid
// 	Difficulty   int    // How many leading zeros required
// }

// // calculateHash generates hash with nonce
// func calculateHash(block Block) string {
// 	record := strconv.Itoa(block.Index) + 
// 	          block.Timestamp + 
// 	          block.Data + 
// 	          block.PreviousHash + 
// 	          strconv.Itoa(block.Nonce)
// 	hash := sha256.New()
// 	hash.Write([]byte(record))
// 	hashed := hash.Sum(nil)
// 	return hex.EncodeToString(hashed)
// }

// // mineBlock performs proof-of-work
// func mineBlock(block *Block) {
// 	target := strings.Repeat("0", block.Difficulty)
	
// 	fmt.Printf("\n⛏️  Mining Block #%d (Difficulty: %d)\n", block.Index, block.Difficulty)
// 	fmt.Printf("   Target: %s...\n", target)
	
// 	startTime := time.Now()
// 	attempts := 0
	
// 	for {
// 		block.Hash = calculateHash(*block)
// 		attempts++
		
// 		// Show progress every 100,000 attempts
// 		if attempts%100000 == 0 {
// 			fmt.Printf("   Attempt: %d | Hash: %s...\n", attempts, block.Hash[:10])
// 		}
		
// 		// Check if hash meets difficulty requirement
// 		if strings.HasPrefix(block.Hash, target) {
// 			elapsed := time.Since(startTime)
// 			fmt.Printf("\n   ✅ Block mined!\n")
// 			fmt.Printf("   Nonce: %d\n", block.Nonce)
// 			fmt.Printf("   Hash: %s\n", block.Hash)
// 			fmt.Printf("   Attempts: %d\n", attempts)
// 			fmt.Printf("   Time: %v\n", elapsed)
// 			break
// 		}
		
// 		block.Nonce++
// 	}
// }

// // createBlock with mining
// func createBlock(prevBlock Block, data string, difficulty int) Block {
// 	newBlock := Block{
// 		Index:        prevBlock.Index + 1,
// 		Timestamp:    time.Now().String(),
// 		Data:         data,
// 		PreviousHash: prevBlock.Hash,
// 		Nonce:        0,
// 		Difficulty:   difficulty,
// 	}
	
// 	mineBlock(&newBlock)
// 	return newBlock
// }

// // createGenesisBlock
// func createGenesisBlock(difficulty int) Block {
// 	genesisBlock := Block{
// 		Index:        0,
// 		Timestamp:    time.Now().String(),
// 		Data:         "Genesis Block",
// 		PreviousHash: "0",
// 		Nonce:        0,
// 		Difficulty:   difficulty,
// 	}
// 	mineBlock(&genesisBlock)
// 	return genesisBlock
// }

// // isBlockValid with difficulty check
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
	
// 	// Check if hash meets difficulty
// 	target := strings.Repeat("0", newBlock.Difficulty)
// 	if !strings.HasPrefix(newBlock.Hash, target) {
// 		return false
// 	}
	
// 	return true
// }

// var Blockchain []Block

// func main() {
// 	fmt.Println("🚀 GoChain Phase 2: Proof-of-Work Mining")
// 	fmt.Println("=========================================\n")
	
// 	// Start with difficulty 3 (3 leading zeros)
// 	difficulty := 3
// 	fmt.Printf("⚙️  Mining Difficulty: %d (hash must start with %d zeros)\n", difficulty, difficulty)
	
// 	// Create genesis block
// 	genesisBlock := createGenesisBlock(difficulty)
// 	Blockchain = append(Blockchain, genesisBlock)
	
// 	// Add blocks with mining
// 	block1 := createBlock(Blockchain[len(Blockchain)-1], "Alice → Bob: 10 BTC", difficulty)
// 	Blockchain = append(Blockchain, block1)
	
// 	block2 := createBlock(Blockchain[len(Blockchain)-1], "Bob → Charlie: 5 BTC", difficulty)
// 	Blockchain = append(Blockchain, block2)
	
// 	// Increase difficulty for next block
// 	difficulty = 4
// 	fmt.Printf("\n🔥 Increasing difficulty to %d!\n", difficulty)
// 	block3 := createBlock(Blockchain[len(Blockchain)-1], "Charlie → Alice: 3 BTC", difficulty)
// 	Blockchain = append(Blockchain, block3)
	
// 	// Display blockchain
// 	fmt.Println("\n\n📊 Complete Blockchain:")
// 	fmt.Println("=======================")
// 	for _, block := range Blockchain {
// 		fmt.Printf("\n🔗 Block #%d\n", block.Index)
// 		fmt.Printf("   Data: %s\n", block.Data)
// 		fmt.Printf("   Nonce: %d\n", block.Nonce)
// 		fmt.Printf("   Difficulty: %d\n", block.Difficulty)
// 		fmt.Printf("   Hash: %s\n", block.Hash)
// 		fmt.Printf("   Previous: %s\n", block.PreviousHash[:10]+"...")
// 	}
	
// 	// Validate chain
// 	fmt.Println("\n\n🔍 Blockchain Validation:")
// 	fmt.Println("=========================")
// 	for i := 1; i < len(Blockchain); i++ {
// 		if isBlockValid(Blockchain[i], Blockchain[i-1]) {
// 			fmt.Printf("✅ Block #%d: Valid (Difficulty %d satisfied)\n", i, Blockchain[i].Difficulty)
// 		} else {
// 			fmt.Printf("❌ Block #%d: INVALID!\n", i)
// 		}
// 	}
	
// 	fmt.Println("\n💡 Key Concepts Demonstrated:")
// 	fmt.Println("   • Miners must find a nonce that produces a hash with N leading zeros")
// 	fmt.Println("   • Higher difficulty = more computation = more secure")
// 	fmt.Println("   • This makes tampering computationally expensive")
// }