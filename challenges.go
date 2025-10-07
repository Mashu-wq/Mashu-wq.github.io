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

// // ============================================
// // CHALLENGE 3: Add Transaction Fees
// // ============================================
// type Transaction struct {
// 	From   string  `json:"from"`
// 	To     string  `json:"to"`
// 	Amount float64 `json:"amount"`
// 	Fee    float64 `json:"fee"` // NEW: Transaction fee
// }

// type Block struct {
// 	Index        int           `json:"index"`
// 	Timestamp    string        `json:"timestamp"`
// 	Transactions []Transaction `json:"transactions"`
// 	PreviousHash string        `json:"previous_hash"`
// 	Hash         string        `json:"hash"`
// 	Nonce        int           `json:"nonce"`
// 	Difficulty   int           `json:"difficulty"`
// 	Miner        string        `json:"miner"` // NEW: Who mined this block
// }

// var (
// 	Blockchain         []Block
// 	PendingTransactions []Transaction
// 	mutex              = &sync.Mutex{}
// 	difficulty         = 2
// 	MaxBlockSize       = 5 // CHALLENGE 2: Block size limit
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
// 	for !strings.HasPrefix(block.Hash, target) {
// 		block.Nonce++
// 		block.Hash = calculateHash(*block)
// 	}
// }

// func createGenesisBlock() Block {
// 	genesis := Block{
// 		Index:        0,
// 		Timestamp:    time.Now().String(),
// 		Transactions: []Transaction{{From: "Network", To: "Genesis", Amount: 0, Fee: 0}},
// 		PreviousHash: "0",
// 		Difficulty:   difficulty,
// 		Miner:        "Genesis",
// 	}
// 	mineBlock(&genesis)
// 	return genesis
// }

// func calculateBalances() map[string]float64 {
// 	wallet := make(map[string]float64)
// 	for _, block := range Blockchain {
// 		for _, tx := range block.Transactions {
// 			wallet[tx.From] -= (tx.Amount + tx.Fee) // Subtract amount AND fee
// 			wallet[tx.To] += tx.Amount              // Only amount goes to recipient
// 			// Fee goes to miner (handled separately)
// 		}
// 	}
// 	return wallet
// }

// // ============================================
// // CHALLENGE 1: Double-Spend Detector
// // ============================================
// func detectDoubleSpend(newTx Transaction, pending []Transaction, blockchain []Block) (bool, string) {
// 	// Calculate current balance
// 	balances := calculateBalances()
	
// 	// Subtract pending transactions
// 	for _, tx := range pending {
// 		if tx.From == newTx.From {
// 			balances[tx.From] -= (tx.Amount + tx.Fee)
// 		}
// 	}
	
// 	// Check if sender has enough
// 	totalCost := newTx.Amount + newTx.Fee
// 	currentBalance := balances[newTx.From]
	
// 	if newTx.From != "Coinbase" && currentBalance < totalCost {
// 		return true, fmt.Sprintf("Double-spend detected! %s has %.2f but trying to spend %.2f (including fee)", 
// 			newTx.From, currentBalance, totalCost)
// 	}
	
// 	// Check for duplicate transactions in pending pool
// 	for _, tx := range pending {
// 		if tx.From == newTx.From && tx.To == newTx.To && tx.Amount == newTx.Amount {
// 			return true, "Duplicate transaction detected in pending pool"
// 		}
// 	}
	
// 	return false, ""
// }

// // ============================================
// // CHALLENGE 2: Block Size Limit
// // ============================================
// func selectTransactionsForBlock(minerAddress string) ([]Transaction, float64) {
// 	mutex.Lock()
// 	defer mutex.Unlock()
	
// 	if len(PendingTransactions) == 0 {
// 		return nil, 0
// 	}
	
// 	// Sort transactions by fee (highest first) - Priority Queue
// 	sortedTxs := make([]Transaction, len(PendingTransactions))
// 	copy(sortedTxs, PendingTransactions)
	
// 	// Simple bubble sort by fee (for educational purposes)
// 	for i := 0; i < len(sortedTxs); i++ {
// 		for j := i + 1; j < len(sortedTxs); j++ {
// 			if sortedTxs[j].Fee > sortedTxs[i].Fee {
// 				sortedTxs[i], sortedTxs[j] = sortedTxs[j], sortedTxs[i]
// 			}
// 		}
// 	}
	
// 	// Select up to MaxBlockSize transactions
// 	selectedCount := len(sortedTxs)
// 	if selectedCount > MaxBlockSize {
// 		selectedCount = MaxBlockSize
// 	}
	
// 	selectedTxs := sortedTxs[:selectedCount]
	
// 	// Calculate total fees
// 	totalFees := 0.0
// 	for _, tx := range selectedTxs {
// 		totalFees += tx.Fee
// 	}
	
// 	// Add mining reward + fees to miner
// 	miningReward := Transaction{
// 		From:   "Coinbase",
// 		To:     minerAddress,
// 		Amount: 50 + totalFees, // 50 BTC base reward + transaction fees
// 		Fee:    0,
// 	}
	
// 	finalTxs := append([]Transaction{miningReward}, selectedTxs...)
	
// 	// Remove selected transactions from pending
// 	remaining := []Transaction{}
// 	for _, pendingTx := range PendingTransactions {
// 		found := false
// 		for _, selectedTx := range selectedTxs {
// 			if pendingTx.From == selectedTx.From && 
// 			   pendingTx.To == selectedTx.To && 
// 			   pendingTx.Amount == selectedTx.Amount {
// 				found = true
// 				break
// 			}
// 		}
// 		if !found {
// 			remaining = append(remaining, pendingTx)
// 		}
// 	}
// 	PendingTransactions = remaining
	
// 	return finalTxs, totalFees
// }

// func enableCORS(w *http.ResponseWriter) {
// 	(*w).Header().Set("Access-Control-Allow-Origin", "*")
// 	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
// 	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type")
// }

// func getBlockchain(w http.ResponseWriter, r *http.Request) {
// 	enableCORS(&w)
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(Blockchain)
// }

// func getBalances(w http.ResponseWriter, r *http.Request) {
// 	enableCORS(&w)
// 	w.Header().Set("Content-Type", "application/json")
// 	balances := calculateBalances()
// 	json.NewEncoder(w).Encode(balances)
// }

// func getPendingTransactions(w http.ResponseWriter, r *http.Request) {
// 	enableCORS(&w)
// 	w.Header().Set("Content-Type", "application/json")
// 	mutex.Lock()
// 	defer mutex.Unlock()
// 	json.NewEncoder(w).Encode(PendingTransactions)
// }

// func addTransaction(w http.ResponseWriter, r *http.Request) {
// 	enableCORS(&w)
	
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
	
// 	// Validation
// 	if tx.From == "" || tx.To == "" || tx.Amount <= 0 {
// 		http.Error(w, "Invalid transaction fields", http.StatusBadRequest)
// 		return
// 	}
	
// 	// Set minimum fee if not provided
// 	if tx.Fee < 0 {
// 		tx.Fee = 0
// 	}
	
// 	// CHALLENGE 1: Check for double-spend
// 	isDoubleSpend, reason := detectDoubleSpend(tx, PendingTransactions, Blockchain)
// 	if isDoubleSpend {
// 		http.Error(w, reason, http.StatusBadRequest)
// 		log.Println("✅ Genesis block created")
// 	log.Println("📝 Initial transactions added to pending pool")
	
// 	// Setup routes
// 	http.HandleFunc("/blockchain", getBlockchain)
// 	http.HandleFunc("/balances", getBalances)
// 	http.HandleFunc("/transaction", addTransaction)
// 	http.HandleFunc("/mine", mineNewBlock)
// 	http.HandleFunc("/pending", getPendingTransactions)
// 	http.HandleFunc("/stats", getStats)
// 	http.HandleFunc("/check-double-spend", checkDoubleSpend)
	
// 	fmt.Println("\n📡 API Endpoints:")
// 	fmt.Println("   GET  http://localhost:8080/blockchain")
// 	fmt.Println("   GET  http://localhost:8080/balances")
// 	fmt.Println("   GET  http://localhost:8080/pending")
// 	fmt.Println("   GET  http://localhost:8080/stats")
// 	fmt.Println("   POST http://localhost:8080/transaction")
// 	fmt.Println("   POST http://localhost:8080/mine?miner=YourName")
// 	fmt.Println("   POST http://localhost:8080/check-double-spend")
// 	fmt.Println()
// 	fmt.Println("🌐 Server starting on http://localhost:8080")
// 	fmt.Println()
// 	fmt.Println("💡 New Features:")
// 	fmt.Println("   🔍 Double-spend detection prevents fraud")
// 	fmt.Println("   📦 Block size limited to", MaxBlockSize, "transactions")
// 	fmt.Println("   💰 Transaction fees go to miners")
// 	fmt.Println("   🏆 Higher fees = higher priority")
// 	fmt.Println()
	
// 	log.Fatal(http.ListenAndServe(":8080", nil))
// }

// Printf("❌ Transaction rejected: %s", reason)
// 		return
// 	}
	
// 	mutex.Lock()
// 	PendingTransactions = append(PendingTransactions, tx)
// 	mutex.Unlock()
	
// 	log.Printf("📝 Transaction added: %s → %s: %.2f BTC (Fee: %.2f)", 
// 		tx.From, tx.To, tx.Amount, tx.Fee)
	
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(map[string]string{
// 		"message": "Transaction added to pending pool",
// 		"status":  "success",
// 	})
// }

// func mineNewBlock(w http.ResponseWriter, r *http.Request) {
// 	enableCORS(&w)
	
// 	// Get miner address from query parameter
// 	minerAddress := r.URL.Query().Get("miner")
// 	if minerAddress == "" {
// 		minerAddress = "DefaultMiner"
// 	}
	
// 	// CHALLENGE 2: Select transactions with block size limit
// 	selectedTxs, totalFees := selectTransactionsForBlock(minerAddress)
	
// 	if len(selectedTxs) == 0 {
// 		http.Error(w, "No transactions to mine", http.StatusBadRequest)
// 		return
// 	}
	
// 	mutex.Lock()
// 	prevBlock := Blockchain[len(Blockchain)-1]
// 	mutex.Unlock()
	
// 	newBlock := Block{
// 		Index:        prevBlock.Index + 1,
// 		Timestamp:    time.Now().String(),
// 		Transactions: selectedTxs,
// 		PreviousHash: prevBlock.Hash,
// 		Difficulty:   difficulty,
// 		Miner:        minerAddress,
// 	}
	
// 	log.Printf("⛏️  %s mining block #%d with %d transactions (Max: %d)...", 
// 		minerAddress, newBlock.Index, len(selectedTxs)-1, MaxBlockSize) // -1 for coinbase
// 	log.Printf("💰 Total fees collected: %.2f BTC", totalFees)
	
// 	mineBlock(&newBlock)
	
// 	mutex.Lock()
// 	Blockchain = append(Blockchain, newBlock)
// 	mutex.Unlock()
	
// 	log.Printf("✅ Block #%d mined by %s! Reward: %.2f BTC", 
// 		newBlock.Index, minerAddress, 50+totalFees)
	
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(map[string]interface{}{
// 		"message":    "Block mined successfully",
// 		"block":      newBlock,
// 		"totalFees":  totalFees,
// 		"reward":     50 + totalFees,
// 		"txIncluded": len(selectedTxs) - 1, // Exclude coinbase
// 		"txRemaining": len(PendingTransactions),
// 	})
// }

// func getStats(w http.ResponseWriter, r *http.Request) {
// 	enableCORS(&w)
// 	w.Header().Set("Content-Type", "application/json")
	
// 	mutex.Lock()
// 	pendingCount := len(PendingTransactions)
// 	mutex.Unlock()
	
// 	totalTx := 0
// 	totalFees := 0.0
// 	for _, block := range Blockchain {
// 		totalTx += len(block.Transactions)
// 		for _, tx := range block.Transactions {
// 			totalFees += tx.Fee
// 		}
// 	}
	
// 	stats := map[string]interface{}{
// 		"total_blocks":         len(Blockchain),
// 		"total_transactions":   totalTx,
// 		"pending_transactions": pendingCount,
// 		"difficulty":           difficulty,
// 		"max_block_size":       MaxBlockSize,
// 		"total_fees_collected": totalFees,
// 		"latest_block_hash":    Blockchain[len(Blockchain)-1].Hash[:16] + "...",
// 		"latest_miner":         Blockchain[len(Blockchain)-1].Miner,
// 	}
	
// 	json.NewEncoder(w).Encode(stats)
// }

// // NEW: Endpoint to check for potential double-spends
// func checkDoubleSpend(w http.ResponseWriter, r *http.Request) {
// 	enableCORS(&w)
	
// 	var tx Transaction
// 	body, _ := io.ReadAll(r.Body)
// 	if err := json.Unmarshal(body, &tx); err != nil {
// 		http.Error(w, "Invalid JSON", http.StatusBadRequest)
// 		return
// 	}
	
// 	isDoubleSpend, reason := detectDoubleSpend(tx, PendingTransactions, Blockchain)
	
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(map[string]interface{}{
// 		"is_double_spend": isDoubleSpend,
// 		"reason":          reason,
// 		"can_proceed":     !isDoubleSpend,
// 	})
// }

// func main() {
// 	fmt.Println("🚀 GoChain: Intermediate Challenges Implementation")
// 	fmt.Println("==================================================")
// 	fmt.Println("✅ Challenge 1: Double-Spend Detector")
// 	fmt.Println("✅ Challenge 2: Block Size Limit (Max:", MaxBlockSize, "transactions)")
// 	fmt.Println("✅ Challenge 3: Transaction Fees\n")
	
// 	// Initialize blockchain
// 	genesisBlock := createGenesisBlock()
// 	Blockchain = append(Blockchain, genesisBlock)
	
// 	// Add some initial transactions with fees
// 	PendingTransactions = append(PendingTransactions,
// 		Transaction{From: "Coinbase", To: "Alice", Amount: 100, Fee: 0},
// 		Transaction{From: "Coinbase", To: "Bob", Amount: 100, Fee: 0},
// 		Transaction{From: "Coinbase", To: "Charlie", Amount: 50, Fee: 0},
// 	)
	
// 	log.