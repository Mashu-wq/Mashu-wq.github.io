// package main

// import (
// 	"crypto/sha256"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	"strconv"
// 	"strings"
// 	"time"
// )

// // Transaction represents a transfer of value
// type Transaction struct {
// 	From   string  `json:"from"`
// 	To     string  `json:"to"`
// 	Amount float64 `json:"amount"`
// }

// // Block with transactions
// type Block struct {
// 	Index        int           `json:"index"`
// 	Timestamp    string        `json:"timestamp"`
// 	Transactions []Transaction `json:"transactions"`
// 	PreviousHash string        `json:"previous_hash"`
// 	Hash         string        `json:"hash"`
// 	Nonce        int           `json:"nonce"`
// 	Difficulty   int           `json:"difficulty"`
// }

// // calculateHash for block with transactions
// func calculateHash(block Block) string {
// 	txData, _ := json.Marshal(block.Transactions)
// 	record := strconv.Itoa(block.Index) +
// 		block.Timestamp +
// 		string(txData) +
// 		block.PreviousHash +
// 		strconv.Itoa(block.Nonce)
	
// 	hash := sha256.New()
// 	hash.Write([]byte(record))
// 	hashed := hash.Sum(nil)
// 	return hex.EncodeToString(hashed)
// }

// // mineBlock performs proof-of-work
// func mineBlock(block *Block) {
// 	target := strings.Repeat("0", block.Difficulty)
// 	fmt.Printf("⛏️  Mining Block #%d...", block.Index)
	
// 	for {
// 		block.Hash = calculateHash(*block)
// 		if strings.HasPrefix(block.Hash, target) {
// 			fmt.Printf(" ✅ Mined! (Nonce: %d)\n", block.Nonce)
// 			break
// 		}
// 		block.Nonce++
// 	}
// }

// // createBlock with transactions
// func createBlock(prevBlock Block, transactions []Transaction, difficulty int) Block {
// 	newBlock := Block{
// 		Index:        prevBlock.Index + 1,
// 		Timestamp:    time.Now().String(),
// 		Transactions: transactions,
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
// 		Index:      0,
// 		Timestamp:  time.Now().String(),
// 		Transactions: []Transaction{
// 			{From: "Network", To: "Genesis", Amount: 0},
// 		},
// 		PreviousHash: "0",
// 		Nonce:        0,
// 		Difficulty:   difficulty,
// 	}
// 	mineBlock(&genesisBlock)
// 	return genesisBlock
// }

// // Wallet keeps track of balances
// type Wallet map[string]float64

// // calculateBalances computes wallet balances from blockchain
// func calculateBalances(blockchain []Block) Wallet {
// 	wallet := make(Wallet)
	
// 	for _, block := range blockchain {
// 		for _, tx := range block.Transactions {
// 			wallet[tx.From] -= tx.Amount
// 			wallet[tx.To] += tx.Amount
// 		}
// 	}
	
// 	return wallet
// }

// // isTransactionValid checks if sender has enough balance
// func isTransactionValid(tx Transaction, wallet Wallet) bool {
// 	if tx.From == "Coinbase" || tx.From == "Network" {
// 		return true // Mining rewards
// 	}
// 	return wallet[tx.From] >= tx.Amount
// }

// var Blockchain []Block

// func main() {
// 	fmt.Println("🚀 GoChain Phase 3: Transaction System")
// 	fmt.Println("=======================================\n")
	
// 	difficulty := 3
	
// 	// Genesis block
// 	genesisBlock := createGenesisBlock(difficulty)
// 	Blockchain = append(Blockchain, genesisBlock)
	
// 	// Block 1: Mining rewards (Coinbase transactions)
// 	block1Txs := []Transaction{
// 		{From: "Coinbase", To: "Alice", Amount: 100},
// 		{From: "Coinbase", To: "Bob", Amount: 100},
// 	}
// 	block1 := createBlock(Blockchain[len(Blockchain)-1], block1Txs, difficulty)
// 	Blockchain = append(Blockchain, block1)
	
// 	// Calculate balances
// 	wallet := calculateBalances(Blockchain)
// 	fmt.Println("\n💰 Wallet Balances:")
// 	for address, balance := range wallet {
// 		if balance != 0 {
// 			fmt.Printf("   %s: %.2f BTC\n", address, balance)
// 		}
// 	}
	
// 	// Block 2: Regular transactions
// 	block2Txs := []Transaction{
// 		{From: "Alice", To: "Bob", Amount: 30},
// 		{From: "Bob", To: "Charlie", Amount: 20},
// 		{From: "Coinbase", To: "Alice", Amount: 50}, // Mining reward
// 	}
	
// 	fmt.Println("\n📋 Validating transactions for Block #2:")
// 	validTxs := []Transaction{}
// 	for _, tx := range block2Txs {
// 		if isTransactionValid(tx, wallet) {
// 			validTxs = append(validTxs, tx)
// 			fmt.Printf("   ✅ %s → %s: %.2f BTC\n", tx.From, tx.To, tx.Amount)
// 		} else {
// 			fmt.Printf("   ❌ %s → %s: %.2f BTC (Insufficient funds)\n", tx.From, tx.To, tx.Amount)
// 		}
// 	}
	
// 	block2 := createBlock(Blockchain[len(Blockchain)-1], validTxs, difficulty)
// 	Blockchain = append(Blockchain, block2)
	
// 	// Update balances
// 	wallet = calculateBalances(Blockchain)
// 	fmt.Println("\n💰 Updated Wallet Balances:")
// 	for address, balance := range wallet {
// 		if balance != 0 {
// 			fmt.Printf("   %s: %.2f BTC\n", address, balance)
// 		}
// 	}
	
// 	// Block 3: Try invalid transaction
// 	block3Txs := []Transaction{
// 		{From: "Charlie", To: "Alice", Amount: 50}, // Charlie doesn't have enough!
// 		{From: "Bob", To: "Alice", Amount: 10},
// 	}
	
// 	fmt.Println("\n📋 Validating transactions for Block #3:")
// 	validTxs = []Transaction{}
// 	for _, tx := range block3Txs {
// 		if isTransactionValid(tx, wallet) {
// 			validTxs = append(validTxs, tx)
// 			fmt.Printf("   ✅ %s → %s: %.2f BTC\n", tx.From, tx.To, tx.Amount)
// 		} else {
// 			fmt.Printf("   ❌ %s → %s: %.2f BTC (Insufficient funds: has %.2f)\n", 
// 				tx.From, tx.To, tx.Amount, wallet[tx.From])
// 		}
// 	}
	
// 	if len(validTxs) > 0 {
// 		block3 := createBlock(Blockchain[len(Blockchain)-1], validTxs, difficulty)
// 		Blockchain = append(Blockchain, block3)
// 	}
	
// 	// Final balances
// 	wallet = calculateBalances(Blockchain)
// 	fmt.Println("\n💰 Final Wallet Balances:")
// 	for address, balance := range wallet {
// 		if balance != 0 {
// 			fmt.Printf("   %s: %.2f BTC\n", address, balance)
// 		}
// 	}
	
// 	// Display blockchain
// 	fmt.Println("\n\n📊 Complete Blockchain with Transactions:")
// 	fmt.Println("==========================================")
// 	for _, block := range Blockchain {
// 		fmt.Printf("\n🔗 Block #%d\n", block.Index)
// 		fmt.Printf("   Hash: %s\n", block.Hash[:20]+"...")
// 		fmt.Printf("   Transactions:\n")
// 		for _, tx := range block.Transactions {
// 			fmt.Printf("      • %s → %s: %.2f BTC\n", tx.From, tx.To, tx.Amount)
// 		}
// 	}
	
// 	fmt.Println("\n💡 Key Concepts:")
// 	fmt.Println("   • Transactions transfer value between addresses")
// 	fmt.Println("   • Balances are calculated from the entire chain")
// 	fmt.Println("   • Invalid transactions (insufficient funds) are rejected")
// 	fmt.Println("   • Miners receive coinbase rewards for mining blocks")
// }