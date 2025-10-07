// package main

// import (
// 	"crypto/sha256"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net/http"
// 	"strconv"
// 	"strings"
// 	"sync"
// 	"time"
// )

// type Transaction struct {
// 	From   string  `json:"from"`
// 	To     string  `json:"to"`
// 	Amount float64 `json:"amount"`
// }

// type Block struct {
// 	Index        int           `json:"index"`
// 	Timestamp    string        `json:"timestamp"`
// 	Transactions []Transaction `json:"transactions"`
// 	PreviousHash string        `json:"previous_hash"`
// 	Hash         string        `json:"hash"`
// 	Nonce        int           `json:"nonce"`
// 	Difficulty   int           `json:"difficulty"`
// }

// var (
// 	Blockchain         []Block
// 	PendingTransactions []Transaction
// 	mutex              = &sync.Mutex{}
// 	difficulty         = 3
// )

// func calculateHash(block Block) string {
// 	txData, _ := json.Marshal(block.Transactions)
// 	record := strconv.Itoa(block.Index) +
// 		block.Timestamp +
// 		string(txData) +
// 		block.PreviousHash +
// 		strconv.Itoa(block.Nonce)
// 	hash := sha256.New()
// 	hash.Write([]byte(record))
// 	return hex.EncodeToString(hash.Sum(nil))
// }

// func mineBlock(block *Block) {
// 	target := strings.Repeat("0", block.Difficulty)
// 	log.Printf("⛏️  Mining block #%d (Difficulty: %d)...", block.Index, block.Difficulty)
// 	startTime := time.Now()
	
// 	for !strings.HasPrefix(block.Hash, target) {
// 		block.Nonce++
// 		block.Hash = calculateHash(*block)
// 	}
	
// 	elapsed := time.Since(startTime)
// 	log.Printf("✅ Block #%d mined! (Nonce: %d, Time: %v)", block.Index, block.Nonce, elapsed)
// }

// func createGenesisBlock() Block {
// 	genesis := Block{
// 		Index:        0,
// 		Timestamp:    time.Now().String(),
// 		Transactions: []Transaction{{From: "Network", To: "Genesis", Amount: 0}},
// 		PreviousHash: "0",
// 		Difficulty:   difficulty,
// 	}
// 	mineBlock(&genesis)
// 	return genesis
// }

// func calculateBalances() map[string]float64 {
// 	wallet := make(map[string]float64)
// 	for _, block := range Blockchain {
// 		for _, tx := range block.Transactions {
// 			wallet[tx.From] -= tx.Amount
// 			wallet[tx.To] += tx.Amount
// 		}
// 	}
// 	return wallet
// }

// // API Handlers

// func getBlockchain(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	json.NewEncoder(w).Encode(Blockchain)
// }

// func getBlock(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	indexStr := r.URL.Query().Get("index")
// 	index, err := strconv.Atoi(indexStr)
	
// 	if err != nil || index < 0 || index >= len(Blockchain) {
// 		http.Error(w, "Invalid block index", http.StatusBadRequest)
// 		return
// 	}
	
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(Blockchain[index])
// }

// func getBalances(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	balances := calculateBalances()
// 	json.NewEncoder(w).Encode(balances)
// }

// func getPendingTransactions(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	mutex.Lock()
// 	defer mutex.Unlock()
// 	json.NewEncoder(w).Encode(PendingTransactions)
// }

// func addTransaction(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
// 	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
// 	if r.Method == "OPTIONS" {
// 		return
// 	}
	
// 	var tx Transaction
// 	body, err := io.ReadAll(r.Body)
// 	if err != nil {
// 		http.Error(w, "Cannot read body", http.StatusBadRequest)
// 		return
// 	}
	
// 	if err := json.Unmarshal(body, &tx); err != nil {
// 		http.Error(w, "Invalid JSON", http.StatusBadRequest)
// 		return
// 	}
	
// 	if tx.From == "" || tx.To == "" || tx.Amount <= 0 {
// 		http.Error(w, "Invalid transaction fields", http.StatusBadRequest)
// 		return
// 	}
	
// 	if tx.From != "Coinbase" {
// 		balances := calculateBalances()
// 		if balances[tx.From] < tx.Amount {
// 			http.Error(w, fmt.Sprintf("Insufficient funds: %s has %.2f", tx.From, balances[tx.From]), http.StatusBadRequest)
// 			return
// 		}
// 	}
	
// 	mutex.Lock()
// 	PendingTransactions = append(PendingTransactions, tx)
// 	mutex.Unlock()
	
// 	log.Printf("📝 Transaction added: %s → %s: %.2f", tx.From, tx.To, tx.Amount)
	
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(map[string]string{
// 		"message": "Transaction added to pending pool",
// 		"status":  "success",
// 	})
// }

// func mineNewBlock(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
	
// 	mutex.Lock()
	
// 	if len(PendingTransactions) == 0 {
// 		mutex.Unlock()
// 		http.Error(w, "No pending transactions to mine", http.StatusBadRequest)
// 		return
// 	}
	
// 	prevBlock := Blockchain[len(Blockchain)-1]
// 	newBlock := Block{
// 		Index:        prevBlock.Index + 1,
// 		Timestamp:    time.Now().String(),
// 		Transactions: append([]Transaction{}, PendingTransactions...),
// 		PreviousHash: prevBlock.Hash,
// 		Difficulty:   difficulty,
// 	}
	
// 	PendingTransactions = []Transaction{}
// 	mutex.Unlock()
	
// 	mineBlock(&newBlock)
	
// 	mutex.Lock()
// 	Blockchain = append(Blockchain, newBlock)
// 	mutex.Unlock()
	
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(map[string]interface{}{
// 		"message": "Block mined successfully",
// 		"block":   newBlock,
// 	})
// }

// func getStats(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
	
// 	mutex.Lock()
// 	pendingCount := len(PendingTransactions)
// 	mutex.Unlock()
	
// 	totalTx := 0
// 	for _, block := range Blockchain {
// 		totalTx += len(block.Transactions)
// 	}
	
// 	stats := map[string]interface{}{
// 		"total_blocks":          len(Blockchain),
// 		"total_transactions":    totalTx,
// 		"pending_transactions":  pendingCount,
// 		"difficulty":            difficulty,
// 		"latest_block_hash":     Blockchain[len(Blockchain)-1].Hash[:16] + "...",
// 	}
	
// 	json.NewEncoder(w).Encode(stats)
// }

// func main() {
// 	fmt.Println("🚀 GoChain Phase 4: REST API Server")
// 	fmt.Println("====================================\n")
	
// 	// Initialize blockchain
// 	genesisBlock := createGenesisBlock()
// 	Blockchain = append(Blockchain, genesisBlock)
	
// 	// Add some initial transactions
// 	PendingTransactions = append(PendingTransactions, 
// 		Transaction{From: "Coinbase", To: "Alice", Amount: 100},
// 		Transaction{From: "Coinbase", To: "Bob", Amount: 100},
// 	)
	
// 	// Setup routes
// 	http.HandleFunc("/blockchain", getBlockchain)
// 	http.HandleFunc("/block", getBlock)
// 	http.HandleFunc("/balances", getBalances)
// 	http.HandleFunc("/transaction", addTransaction)
// 	http.HandleFunc("/mine", mineNewBlock)
// 	http.HandleFunc("/pending", getPendingTransactions)
// 	http.HandleFunc("/stats", getStats)
	
// 	fmt.Println("📡 API Endpoints:")
// 	fmt.Println("   GET  http://localhost:8080/blockchain        - View entire blockchain")
// 	fmt.Println("   GET  http://localhost:8080/block?index=0     - View specific block")
// 	fmt.Println("   GET  http://localhost:8080/balances          - View all balances")
// 	fmt.Println("   GET  http://localhost:8080/pending           - View pending transactions")
// 	fmt.Println("   GET  http://localhost:8080/stats             - View blockchain stats")
// 	fmt.Println("   POST http://localhost:8080/transaction       - Add new transaction")
// 	fmt.Println("   POST http://localhost:8080/mine              - Mine pending transactions")
// 	fmt.Println()
// 	fmt.Println("🌐 Server starting on http://localhost:8080")
// 	fmt.Println("   Press Ctrl+C to stop\n")
	
// 	log.Fatal(http.ListenAndServe(":8080", nil))
// }