package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Transaction представляє структуру транзакції [cite: 32]
type Transaction struct {
	Sender    string  `json:"sender"`    // [cite: 30]
	Recipient string  `json:"recipient"` // [cite: 30]
	Amount    float64 `json:"amount"`    // [cite: 30]
}

// Block представляє структуру одного блоку в ланцюзі
type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	Proof        int           `json:"proof"`
	PreviousHash string        `json:"previous_hash"`
	Hash         string        `json:"hash"`
}

// Blockchain відповідає за управління ланцюгом та мемпулом [cite: 36]
type Blockchain struct {
	Chain   []Block       `json:"chain"`
	Mempool []Transaction `json:"mempool"` // [cite: 33, 36]
}

// NewBlockchain ініціалізує блокчейн із генезис-блоком [cite: 51]
func NewBlockchain() *Blockchain {
	bc := &Blockchain{
		Chain:   []Block{},
		Mempool: []Transaction{},
	}
	// Створення генезис-блоку
	bc.AddBlock(100, 1742837656, "0")
	return bc
}

// AddBlock додає новий блок до ланцюга [cite: 50]
func (bc *Blockchain) AddBlock(proof int, timestamp int64, previousHash string) Block {
	block := Block{
		Index:        len(bc.Chain),
		Timestamp:    timestamp,
		Transactions: bc.Mempool,
		Proof:        proof,
		PreviousHash: previousHash,
	}
	block.Hash = bc.calculateHash(block)
	bc.Chain = append(bc.Chain, block)
	bc.Mempool = []Transaction{} // Очищення мемпулу після майнінгу [cite: 85]
	return block
}

func (bc *Blockchain) calculateHash(b Block) string {
	data, _ := json.Marshal(b.Transactions)
	record := fmt.Sprintf("%d%d%s%d%s", b.Index, b.Timestamp, string(data), b.Proof, b.PreviousHash)
	h := sha256.New()
	h.Write([]byte(record))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// ProofOfWork реалізує простий алгоритм консенсусу [cite: 46, 47, 56]
func (bc *Blockchain) proofOfWork() (int, int64) {
	proof := 0
	timestamp := time.Now().Unix()
	for !bc.validProof(proof) {
		proof++
	}
	return proof, timestamp
}

func (bc *Blockchain) validProof(proof int) bool {
	guess := fmt.Sprintf("%d", proof)
	h := sha256.New()
	h.Write([]byte(guess))
	hashStr := fmt.Sprintf("%x", h.Sum(nil))
	return strings.HasPrefix(hashStr, "0000") // Вимога префікса "0000" [cite: 47]
}

// createResponse стандартизує відповіді API [cite: 38, 39]
func createResponse(status string, data interface{}) map[string]interface{} {
	return map[string]interface{}{
		"status": status,
		"data":   data,
	}
}

// API Handlers [cite: 42, 45, 50]

func (bc *Blockchain) getBlockchain(c *gin.Context) {
	response := createResponse("success", bc.Chain) // [cite: 41, 54]
	c.JSON(http.StatusOK, response)
}

func (bc *Blockchain) addTransaction(c *gin.Context) {
	var tx Transaction
	if err := c.ShouldBindJSON(&tx); err != nil { // [cite: 44]
		c.JSON(http.StatusBadRequest, createResponse("error", "Invalid transaction data"))
		return
	}
	bc.Mempool = append(bc.Mempool, tx) // Додавання в Mempool [cite: 43, 82]
	c.JSON(http.StatusOK, createResponse("success", map[string]string{"message": "Transaction added to mempool"}))
}

func (bc *Blockchain) mineBlock(c *gin.Context) {
	proof, timestamp := bc.proofOfWork() // [cite: 46, 56]
	previousHash := bc.Chain[len(bc.Chain)-1].Hash
	block := bc.AddBlock(proof, timestamp, previousHash) // [cite: 48, 50]

	c.JSON(http.StatusOK, createResponse("success", block))
}

func main() {
	bc := NewBlockchain() // [cite: 51]
	r := gin.Default()    // [cite: 52]

	// Налаштування маршрутів [cite: 53]
	r.GET("/blockchain", bc.getBlockchain)    // [cite: 54, 84]
	r.POST("/transaction", bc.addTransaction) // [cite: 55, 83]
	r.GET("/mine", bc.mineBlock)              // [cite: 56, 85]

	fmt.Println("Server running on port 8088...") // [cite: 57]
	r.Run(":8088")                                // [cite: 57, 59]
}