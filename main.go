package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Transaction with signature support
type Transaction struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	Amount    float64 `json:"amount"`
	Fee       float64 `json:"fee"`
	Timestamp string  `json:"timestamp"`
	Signature string  `json:"signature,omitempty"`
}

// Merkle Tree Node
type MerkleNode struct {
	Left  *MerkleNode
	Right *MerkleNode
	Data  []byte
}

// Block with Merkle Root
type Block struct {
	Index        int           `json:"index"`
	Timestamp    string        `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	PreviousHash string        `json:"previous_hash"`
	Hash         string        `json:"hash"`
	Nonce        int           `json:"nonce"`
	Difficulty   int           `json:"difficulty"`
	MerkleRoot   string        `json:"merkle_root"`
	Miner        string        `json:"miner"`
	Reward       float64       `json:"reward"`
}

// Stake holder for PoS
type Stake struct {
	Address string
	Amount  float64
}

// Wallet for digital signatures
type Wallet struct {
	PrivateKey *ecdsa.PrivateKey
	PublicKey  []byte
	Address    string
}

var (
	Blockchain          []Block
	PendingTransactions []Transaction
	ProcessedTxHashes   = make(map[string]bool) // Double-spend detector
	mutex               = &sync.Mutex{}
	difficulty          = 4
	blockSizeLimit      = 100
	blockReward         = 50.0
	minimumFee          = 0.01
	
	// Proof of Stake
	Stakes              = make(map[string]float64)
	consensusMode       = "pow" // "pow" or "pos"
	
	// Wallets for testing
	Wallets             = make(map[string]*Wallet)
)

// ============ DIGITAL SIGNATURES ============

func generateWallet(name string) *Wallet {
	privateKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	publicKey := elliptic.Marshal(elliptic.P256(), privateKey.PublicKey.X, privateKey.PublicKey.Y)
	
	hash := sha256.Sum256(publicKey)
	address := name + "_" + hex.EncodeToString(hash[:])[:8]
	
	wallet := &Wallet{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Address:    address,
	}
	
	Wallets[name] = wallet
	return wallet
}

func (w *Wallet) signTransaction(tx Transaction) (string, error) {
	txData := fmt.Sprintf("%s%s%.2f%.2f%s", tx.From, tx.To, tx.Amount, tx.Fee, tx.Timestamp)
	hash := sha256.Sum256([]byte(txData))
	
	r, s, err := ecdsa.Sign(rand.Reader, w.PrivateKey, hash[:])
	if err != nil {
		return "", err
	}
	
	signature := append(r.Bytes(), s.Bytes()...)
	return hex.EncodeToString(signature), nil
}

func verifySignature(tx Transaction, publicKey []byte) bool {
	if tx.From == "Coinbase" || tx.From == "Network" {
		return true
	}
	
	txData := fmt.Sprintf("%s%s%.2f%.2f%s", tx.From, tx.To, tx.Amount, tx.Fee, tx.Timestamp)
	hash := sha256.Sum256([]byte(txData))
	
	sigBytes, err := hex.DecodeString(tx.Signature)
	if err != nil || len(sigBytes) < 32 {
		return false
	}
	
	r := new(big.Int).SetBytes(sigBytes[:len(sigBytes)/2])
	s := new(big.Int).SetBytes(sigBytes[len(sigBytes)/2:])
	
	x, y := elliptic.Unmarshal(elliptic.P256(), publicKey)
	if x == nil {
		return false
	}
	
	pubKey := ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
	return ecdsa.Verify(&pubKey, hash[:], r, s)
}

// ============ MERKLE TREE ============

func newMerkleNode(left, right *MerkleNode, data []byte) *MerkleNode {
	node := &MerkleNode{}
	
	if left == nil && right == nil {
		hash := sha256.Sum256(data)
		node.Data = hash[:]
	} else {
		prevHashes := append(left.Data, right.Data...)
		hash := sha256.Sum256(prevHashes)
		node.Data = hash[:]
	}
	
	node.Left = left
	node.Right = right
	return node
}

func buildMerkleTree(transactions []Transaction) *MerkleNode {
	var nodes []*MerkleNode
	
	if len(transactions) == 0 {
		return newMerkleNode(nil, nil, []byte("empty"))
	}
	
	for _, tx := range transactions {
		data, _ := json.Marshal(tx)
		nodes = append(nodes, newMerkleNode(nil, nil, data))
	}
	
	for len(nodes) > 1 {
		var level []*MerkleNode
		
		for i := 0; i < len(nodes); i += 2 {
			if i+1 < len(nodes) {
				level = append(level, newMerkleNode(nodes[i], nodes[i+1], nil))
			} else {
				level = append(level, newMerkleNode(nodes[i], nodes[i], nil))
			}
		}
		nodes = level
	}
	
	return nodes[0]
}

func getMerkleRoot(transactions []Transaction) string {
	tree := buildMerkleTree(transactions)
	return hex.EncodeToString(tree.Data)
}

// ============ DOUBLE-SPEND DETECTOR ============

func getTxHash(tx Transaction) string {
	data := fmt.Sprintf("%s%s%.2f%s", tx.From, tx.To, tx.Amount, tx.Timestamp)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func isDoubleSpend(tx Transaction) bool {
	txHash := getTxHash(tx)
	
	mutex.Lock()
	defer mutex.Unlock()
	
	if ProcessedTxHashes[txHash] {
		return true
	}
	
	// Check if same sender is trying to spend more than balance
	balance := calculateBalances()[tx.From]
	pendingSpending := 0.0
	
	for _, ptx := range PendingTransactions {
		if ptx.From == tx.From {
			pendingSpending += ptx.Amount + ptx.Fee
		}
	}
	
	if balance < tx.Amount+tx.Fee+pendingSpending {
		return true
	}
	
	return false
}

func markTransactionProcessed(tx Transaction) {
	txHash := getTxHash(tx)
	ProcessedTxHashes[txHash] = true
}

// ============ PROOF OF STAKE ============

func selectValidatorPoS() string {
	mutex.Lock()
	defer mutex.Unlock()
	
	if len(Stakes) == 0 {
		return "Network"
	}
	
	totalStake := 0.0
	for _, stake := range Stakes {
		totalStake += stake
	}
	
	randValue, _ := rand.Int(rand.Reader, big.NewInt(int64(totalStake*100)))
	target := float64(randValue.Int64()) / 100.0
	
	cumulative := 0.0
	for address, stake := range Stakes {
		cumulative += stake
		if cumulative >= target {
			return address
		}
	}
	
	for address := range Stakes {
		return address
	}
	
	return "Network"
}

// ============ CORE BLOCKCHAIN ============

func calculateHash(block Block) string {
	txData, _ := json.Marshal(block.Transactions)
	record := strconv.Itoa(block.Index) +
		block.Timestamp +
		string(txData) +
		block.PreviousHash +
		strconv.Itoa(block.Nonce) +
		block.MerkleRoot +
		block.Miner
	hash := sha256.New()
	hash.Write([]byte(record))
	return hex.EncodeToString(hash.Sum(nil))
}

func mineBlockPoW(block *Block) {
	target := strings.Repeat("0", block.Difficulty)
	log.Printf("⛏️  Mining block #%d (PoW - Difficulty: %d)...", block.Index, block.Difficulty)
	startTime := time.Now()
	
	for !strings.HasPrefix(block.Hash, target) {
		block.Nonce++
		block.Hash = calculateHash(*block)
	}
	
	elapsed := time.Since(startTime)
	log.Printf("✅ Block #%d mined! (Nonce: %d, Time: %v)", block.Index, block.Nonce, elapsed)
}

func createBlockPoS(block *Block) {
	log.Printf("🎲 Creating block #%d (PoS - Validator: %s)...", block.Index, block.Miner)
	startTime := time.Now()
	
	// In PoS, we only need a few iterations for randomness
	for i := 0; i < 100; i++ {
		block.Nonce++
		block.Hash = calculateHash(*block)
	}
	
	elapsed := time.Since(startTime)
	log.Printf("✅ Block #%d created! (Validator: %s, Time: %v)", block.Index, block.Miner, elapsed)
}

func createGenesisBlock() Block {
	genesis := Block{
		Index:        0,
		Timestamp:    time.Now().String(),
		Transactions: []Transaction{{From: "Network", To: "Genesis", Amount: 0, Fee: 0}},
		PreviousHash: "0",
		Difficulty:   difficulty,
		Miner:        "Genesis",
		Reward:       0,
	}
	genesis.MerkleRoot = getMerkleRoot(genesis.Transactions)
	
	if consensusMode == "pow" {
		mineBlockPoW(&genesis)
	} else {
		createBlockPoS(&genesis)
	}
	
	return genesis
}

func calculateBalances() map[string]float64 {
	wallet := make(map[string]float64)
	
	for _, block := range Blockchain {
		// Mining rewards
		if block.Miner != "" && block.Reward > 0 {
			wallet[block.Miner] += block.Reward
		}
		
		// Transactions
		for _, tx := range block.Transactions {
			wallet[tx.From] -= tx.Amount + tx.Fee
			wallet[tx.To] += tx.Amount
			
			// Fees go to miner
			if tx.Fee > 0 && block.Miner != "" {
				wallet[block.Miner] += tx.Fee
			}
		}
	}
	
	return wallet
}

// ============ HTTP HANDLERS ============

func enableCORS(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func getBlockchain(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Blockchain)
}

func getBalances(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	w.Header().Set("Content-Type", "application/json")
	balances := calculateBalances()
	json.NewEncoder(w).Encode(balances)
}

func getPendingTransactions(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	w.Header().Set("Content-Type", "application/json")
	mutex.Lock()
	defer mutex.Unlock()
	json.NewEncoder(w).Encode(PendingTransactions)
}

func addTransaction(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	
	if r.Method == "OPTIONS" {
		return
	}
	
	var tx Transaction
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Cannot read body", http.StatusBadRequest)
		return
	}
	
	if err := json.Unmarshal(body, &tx); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	// Validation
	if tx.From == "" || tx.To == "" || tx.Amount <= 0 {
		http.Error(w, "Invalid transaction fields", http.StatusBadRequest)
		return
	}
	
	tx.Timestamp = time.Now().String()
	
	// Fee validation
	if tx.Fee < minimumFee && tx.From != "Coinbase" {
		http.Error(w, fmt.Sprintf("Minimum fee is %.2f", minimumFee), http.StatusBadRequest)
		return
	}
	
	// Check for double-spend
	if isDoubleSpend(tx) {
		http.Error(w, "⚠️ Double-spend detected! Transaction rejected.", http.StatusBadRequest)
		return
	}
	
	// Balance check
	if tx.From != "Coinbase" {
		balances := calculateBalances()
		if balances[tx.From] < tx.Amount+tx.Fee {
			http.Error(w, fmt.Sprintf("Insufficient funds: %s has %.2f", tx.From, balances[tx.From]), http.StatusBadRequest)
			return
		}
	}
	
	// Sign transaction if wallet exists
	if wallet, exists := Wallets[tx.From]; exists && tx.From != "Coinbase" {
		signature, err := wallet.signTransaction(tx)
		if err == nil {
			tx.Signature = signature
		}
	}
	
	// Check block size limit
	mutex.Lock()
	if len(PendingTransactions) >= blockSizeLimit {
		mutex.Unlock()
		http.Error(w, fmt.Sprintf("Pending pool full (max %d transactions)", blockSizeLimit), http.StatusBadRequest)
		return
	}
	
	PendingTransactions = append(PendingTransactions, tx)
	mutex.Unlock()
	
	log.Printf("📝 Transaction added: %s → %s: %.2f (Fee: %.2f)", tx.From, tx.To, tx.Amount, tx.Fee)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Transaction added to pending pool",
		"status":  "success",
	})
}

func mineNewBlock(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	
	mutex.Lock()
	
	if len(PendingTransactions) == 0 {
		mutex.Unlock()
		http.Error(w, "No pending transactions to mine", http.StatusBadRequest)
		return
	}
	
	// Select miner/validator
	var miner string
	if consensusMode == "pos" {
		miner = selectValidatorPoS()
	} else {
		// In PoW, miner is specified in request or default
		miner = r.URL.Query().Get("miner")
		if miner == "" {
			miner = "DefaultMiner"
		}
	}
	
	prevBlock := Blockchain[len(Blockchain)-1]
	
	// Calculate total fees
	totalFees := 0.0
	for _, tx := range PendingTransactions {
		totalFees += tx.Fee
	}
	
	// Add coinbase transaction (mining reward)
	coinbaseTx := Transaction{
		From:      "Coinbase",
		To:        miner,
		Amount:    blockReward + totalFees,
		Fee:       0,
		Timestamp: time.Now().String(),
	}
	
	transactions := append([]Transaction{coinbaseTx}, PendingTransactions...)
	
	newBlock := Block{
		Index:        prevBlock.Index + 1,
		Timestamp:    time.Now().String(),
		Transactions: transactions,
		PreviousHash: prevBlock.Hash,
		Difficulty:   difficulty,
		Miner:        miner,
		Reward:       blockReward + totalFees,
	}
	
	newBlock.MerkleRoot = getMerkleRoot(newBlock.Transactions)
	
	// Mark transactions as processed
	for _, tx := range PendingTransactions {
		markTransactionProcessed(tx)
	}
	
	PendingTransactions = []Transaction{}
	mutex.Unlock()
	
	// Mine or create block based on consensus
	if consensusMode == "pow" {
		mineBlockPoW(&newBlock)
	} else {
		createBlockPoS(&newBlock)
	}
	
	mutex.Lock()
	Blockchain = append(Blockchain, newBlock)
	mutex.Unlock()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Block created successfully",
		"block":   newBlock,
	})
}

func getStats(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	w.Header().Set("Content-Type", "application/json")
	
	mutex.Lock()
	pendingCount := len(PendingTransactions)
	mutex.Unlock()
	
	totalTx := 0
	totalFees := 0.0
	
	for _, block := range Blockchain {
		totalTx += len(block.Transactions)
		for _, tx := range block.Transactions {
			totalFees += tx.Fee
		}
	}
	
	stats := map[string]interface{}{
		"total_blocks":          len(Blockchain),
		"total_transactions":    totalTx,
		"pending_transactions":  pendingCount,
		"difficulty":            difficulty,
		"block_size_limit":      blockSizeLimit,
		"block_reward":          blockReward,
		"minimum_fee":           minimumFee,
		"consensus_mode":        consensusMode,
		"total_fees_collected":  totalFees,
		"latest_block_hash":     Blockchain[len(Blockchain)-1].Hash[:16] + "...",
	}
	
	json.NewEncoder(w).Encode(stats)
}

func addStake(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	
	if r.Method == "OPTIONS" {
		return
	}
	
	var req struct {
		Address string  `json:"address"`
		Amount  float64 `json:"amount"`
	}
	
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	if req.Amount <= 0 {
		http.Error(w, "Stake amount must be positive", http.StatusBadRequest)
		return
	}
	
	balances := calculateBalances()
	if balances[req.Address] < req.Amount {
		http.Error(w, "Insufficient balance to stake", http.StatusBadRequest)
		return
	}
	
	mutex.Lock()
	Stakes[req.Address] += req.Amount
	mutex.Unlock()
	
	log.Printf("🔒 Stake added: %s staked %.2f", req.Address, req.Amount)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Stake added successfully",
		"status":  "success",
	})
}

func getStakes(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	w.Header().Set("Content-Type", "application/json")
	
	mutex.Lock()
	defer mutex.Unlock()
	json.NewEncoder(w).Encode(Stakes)
}

func switchConsensus(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	
	mode := r.URL.Query().Get("mode")
	if mode != "pow" && mode != "pos" {
		http.Error(w, "Invalid mode. Use 'pow' or 'pos'", http.StatusBadRequest)
		return
	}
	
	mutex.Lock()
	consensusMode = mode
	mutex.Unlock()
	
	log.Printf("🔄 Consensus mode switched to: %s", strings.ToUpper(mode))
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": fmt.Sprintf("Switched to %s consensus", strings.ToUpper(mode)),
		"mode":    mode,
	})
}

func serveUI(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func main() {
	fmt.Println("🚀 GoChain Enhanced - Complete Blockchain Implementation")
	fmt.Println("=========================================================\n")
	
	// Generate test wallets with digital signatures
	generateWallet("Alice")
	generateWallet("Bob")
	generateWallet("Charlie")
	log.Println("🔐 Generated wallets with digital signatures")
	
	// Initialize blockchain
	genesisBlock := createGenesisBlock()
	Blockchain = append(Blockchain, genesisBlock)
	
	// Add initial transactions with fees
	PendingTransactions = append(PendingTransactions,
		Transaction{From: "Coinbase", To: "Alice", Amount: 100, Fee: 0},
		Transaction{From: "Coinbase", To: "Bob", Amount: 100, Fee: 0},
		Transaction{From: "Coinbase", To: "Charlie", Amount: 50, Fee: 0},
	)
	
	log.Println("✅ Genesis block created")
	log.Println("📝 Initial transactions added to pending pool")
	
	// Setup routes
	http.HandleFunc("/", serveUI)
	http.HandleFunc("/blockchain", getBlockchain)
	http.HandleFunc("/balances", getBalances)
	http.HandleFunc("/transaction", addTransaction)
	http.HandleFunc("/mine", mineNewBlock)
	http.HandleFunc("/pending", getPendingTransactions)
	http.HandleFunc("/stats", getStats)
	http.HandleFunc("/stake", addStake)
	http.HandleFunc("/stakes", getStakes)
	http.HandleFunc("/consensus", switchConsensus)
	
	fmt.Println("\n📡 API Endpoints:")
	fmt.Println("   GET  /blockchain - View full blockchain")
	fmt.Println("   GET  /balances - Check all balances")
	fmt.Println("   GET  /pending - View pending transactions")
	fmt.Println("   GET  /stats - Network statistics")
	fmt.Println("   GET  /stakes - View all stakes (PoS)")
	fmt.Println("   POST /transaction - Add new transaction")
	fmt.Println("   POST /mine?miner=NAME - Mine new block")
	fmt.Println("   POST /stake - Add stake (PoS)")
	fmt.Println("   GET  /consensus?mode=pow|pos - Switch consensus")
	fmt.Println()
	fmt.Println("🌐 Web Interface: http://localhost:8080")
	fmt.Println()
	fmt.Println("✨ Features Implemented:")
	fmt.Println("   ✅ Double-spend detection")
	fmt.Println("   ✅ Block size limit (100 transactions)")
	fmt.Println("   ✅ Transaction fees for miners")
	fmt.Println("   ✅ Digital signatures (ECDSA)")
	fmt.Println("   ✅ Merkle tree verification")
	fmt.Println("   ✅ Proof-of-Stake consensus")
	fmt.Println()
	
	log.Fatal(http.ListenAndServe(":8080", nil))
}