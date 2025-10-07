// package main

// import (
// 	"bytes"
// 	"crypto/sha256"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net/http"
// 	"os"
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

// type Node struct {
// 	Address    string
// 	Blockchain []Block
// 	Peers      []string
// 	mutex      *sync.Mutex
// 	difficulty int
// 	pending    []Transaction
// }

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

// func createGenesisBlock(difficulty int) Block {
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
// 	target := strings.Repeat("0", newBlock.Difficulty)
// 	if !strings.HasPrefix(newBlock.Hash, target) {
// 		return false
// 	}
// 	return true
// }

// func isChainValid(chain []Block) bool {
// 	for i := 1; i < len(chain); i++ {
// 		if !isBlockValid(chain[i], chain[i-1]) {
// 			return false
// 		}
// 	}
// 	return true
// }

// func (node *Node) replaceChain(newChain []Block) bool {
// 	node.mutex.Lock()
// 	defer node.mutex.Unlock()
	
// 	if len(newChain) > len(node.Blockchain) && isChainValid(newChain) {
// 		log.Printf("🔄 Replacing chain: %d blocks → %d blocks", len(node.Blockchain), len(newChain))
// 		node.Blockchain = newChain
// 		return true
// 	}
// 	return false
// }

// func (node *Node) syncWithPeers() {
// 	for _, peer := range node.Peers {
// 		resp, err := http.Get(peer + "/blockchain")
// 		if err != nil {
// 			continue
// 		}
		
// 		var peerChain []Block
// 		json.NewDecoder(resp.Body).Decode(&peerChain)
// 		resp.Body.Close()
		
// 		node.replaceChain(peerChain)
// 	}
// }

// func (node *Node) broadcastBlock(block Block) {
// 	data, _ := json.Marshal(block)
// 	for _, peer := range node.Peers {
// 		go http.Post(peer+"/block/new", "application/json", bytes.NewBuffer(data))
// 	}
// }

// // HTTP Handlers
// func (node *Node) handleGetBlockchain(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	node.mutex.Lock()
// 	defer node.mutex.Unlock()
// 	json.NewEncoder(w).Encode(node.Blockchain)
// }

// func (node *Node) handleGetStats(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
	
// 	node.mutex.Lock()
// 	stats := map[string]interface{}{
// 		"node_address":    node.Address,
// 		"total_blocks":    len(node.Blockchain),
// 		"connected_peers": len(node.Peers),
// 		"peers":           node.Peers,
// 		"latest_hash":     node.Blockchain[len(node.Blockchain)-1].Hash[:16] + "...",
// 	}
// 	node.mutex.Unlock()
	
// 	json.NewEncoder(w).Encode(stats)
// }

// func (node *Node) handleAddTransaction(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
// 	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
// 	if r.Method == "OPTIONS" {
// 		return
// 	}
	
// 	var tx Transaction
// 	body, _ := io.ReadAll(r.Body)
// 	if err := json.Unmarshal(body, &tx); err != nil {
// 		http.Error(w, "Invalid JSON", http.StatusBadRequest)
// 		return
// 	}
	
// 	node.mutex.Lock()
// 	node.pending = append(node.pending, tx)
// 	node.mutex.Unlock()
	
// 	log.Printf("📝 [%s] Transaction added: %s → %s: %.2f", node.Address, tx.From, tx.To, tx.Amount)
	
// 	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
// }

// func (node *Node) handleMine(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
	
// 	node.mutex.Lock()
// 	if len(node.pending) == 0 {
// 		node.mutex.Unlock()
// 		http.Error(w, "No pending transactions", http.StatusBadRequest)
// 		return
// 	}
	
// 	prevBlock := node.Blockchain[len(node.Blockchain)-1]
// 	newBlock := Block{
// 		Index:        prevBlock.Index + 1,
// 		Timestamp:    time.Now().String(),
// 		Transactions: append([]Transaction{}, node.pending...),
// 		PreviousHash: prevBlock.Hash,
// 		Difficulty:   node.difficulty,
// 	}
// 	node.pending = []Transaction{}
// 	node.mutex.Unlock()
	
// 	log.Printf("⛏️  [%s] Mining block #%d...", node.Address, newBlock.Index)
// 	mineBlock(&newBlock)
// 	log.Printf("✅ [%s] Block #%d mined!", node.Address, newBlock.Index)
	
// 	node.mutex.Lock()
// 	node.Blockchain = append(node.Blockchain, newBlock)
// 	node.mutex.Unlock()
	
// 	// Broadcast to peers
// 	go node.broadcastBlock(newBlock)
	
// 	json.NewEncoder(w).Encode(map[string]interface{}{
// 		"message": "Block mined",
// 		"block":   newBlock,
// 	})
// }

// func (node *Node) handleReceiveBlock(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
	
// 	var newBlock Block
// 	body, _ := io.ReadAll(r.Body)
// 	if err := json.Unmarshal(body, &newBlock); err != nil {
// 		http.Error(w, "Invalid block", http.StatusBadRequest)
// 		return
// 	}
	
// 	node.mutex.Lock()
// 	lastBlock := node.Blockchain[len(node.Blockchain)-1]
	
// 	if isBlockValid(newBlock, lastBlock) {
// 		node.Blockchain = append(node.Blockchain, newBlock)
// 		log.Printf("✅ [%s] Received and added block #%d from network", node.Address, newBlock.Index)
// 		node.mutex.Unlock()
// 		json.NewEncoder(w).Encode(map[string]string{"status": "accepted"})
// 	} else {
// 		node.mutex.Unlock()
// 		log.Printf("❌ [%s] Rejected invalid block #%d", node.Address, newBlock.Index)
// 		// Sync with network
// 		go node.syncWithPeers()
// 		http.Error(w, "Invalid block", http.StatusBadRequest)
// 	}
// }

// func (node *Node) handleAddPeer(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
// 	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
// 	if r.Method == "OPTIONS" {
// 		return
// 	}
	
// 	var data map[string]string
// 	json.NewDecoder(r.Body).Decode(&data)
// 	peerAddr := data["address"]
	
// 	node.mutex.Lock()
// 	for _, p := range node.Peers {
// 		if p == peerAddr {
// 			node.mutex.Unlock()
// 			json.NewEncoder(w).Encode(map[string]string{"status": "already connected"})
// 			return
// 		}
// 	}
// 	node.Peers = append(node.Peers, peerAddr)
// 	node.mutex.Unlock()
	
// 	log.Printf("🤝 [%s] Connected to peer: %s", node.Address, peerAddr)
	
// 	// Sync blockchain with new peer
// 	go node.syncWithPeers()
	
// 	json.NewEncoder(w).Encode(map[string]string{"status": "peer added"})
// }

// func (node *Node) handleSync(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	node.syncWithPeers()
// 	json.NewEncoder(w).Encode(map[string]string{"status": "synced"})
// }

// func startNode(port string, peers []string) {
// 	node := &Node{
// 		Address:    "http://localhost:" + port,
// 		Blockchain: []Block{},
// 		Peers:      peers,
// 		mutex:      &sync.Mutex{},
// 		difficulty: 3,
// 		pending:    []Transaction{},
// 	}
	
// 	// Create genesis or sync
// 	if len(peers) == 0 {
// 		genesis := createGenesisBlock(node.difficulty)
// 		node.Blockchain = append(node.Blockchain, genesis)
// 		log.Printf("🌱 [%s] Genesis block created", node.Address)
// 	} else {
// 		node.syncWithPeers()
// 		if len(node.Blockchain) == 0 {
// 			genesis := createGenesisBlock(node.difficulty)
// 			node.Blockchain = append(node.Blockchain, genesis)
// 		}
// 	}
	
// 	// Setup routes
// 	http.HandleFunc("/blockchain", node.handleGetBlockchain)
// 	http.HandleFunc("/stats", node.handleGetStats)
// 	http.HandleFunc("/transaction", node.handleAddTransaction)
// 	http.HandleFunc("/mine", node.handleMine)
// 	http.HandleFunc("/block/new", node.handleReceiveBlock)
// 	http.HandleFunc("/peer", node.handleAddPeer)
// 	http.HandleFunc("/sync", node.handleSync)
	
// 	fmt.Printf("\n🌐 Node started: %s\n", node.Address)
// 	fmt.Printf("   Connected peers: %v\n", node.Peers)
// 	fmt.Println()
	
// 	log.Fatal(http.ListenAndServe(":"+port, nil))
// }

// func main() {
// 	fmt.Println("🚀 GoChain Phase 5: Multi-Node Network with Consensus")
// 	fmt.Println("======================================================")
	
// 	if len(os.Args) < 2 {
// 		fmt.Println("\nUsage: go run network.go <port> [peer1] [peer2] ...")
// 		fmt.Println("\nExamples:")
// 		fmt.Println("  Terminal 1: go run network.go 8080")
// 		fmt.Println("  Terminal 2: go run network.go 8081 http://localhost:8080")
// 		fmt.Println("  Terminal 3: go run network.go 8082 http://localhost:8080 http://localhost:8081")
// 		os.Exit(1)
// 	}
	
// 	port := os.Args[1]
// 	peers := os.Args[2:]
	
// 	startNode(port, peers)
// }