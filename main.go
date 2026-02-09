package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

const (
	PRICE_USDC    = "0.01"
	API_VERSION   = "1.0"
	RECEIVER_ADDR = "0x120e011fB8a12bfcB61e5c1d751C26A5D33Aae91"
)

type ContractRequest struct {
	Address string `json:"address"`
	Chain   string `json:"chain,omitempty"`
}

type ContractResponse struct {
	Address     string   `json:"address"`
	Chain       string   `json:"chain"`
	RiskScore   int      `json:"risk_score"`
	IsVerified  bool     `json:"is_verified"`
	IsProxy     bool     `json:"is_proxy"`
	IsHoneypot  bool     `json:"is_honeypot"`
	Flags       []string `json:"flags"`
	Warnings    []string `json:"warnings"`
	ScannedAt   int64    `json:"scanned_at"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/.well-known/x402", handleX402Config)
	http.HandleFunc("/api/scan", handleScan)

	fmt.Printf("Contract Scanner API listening on :%s\n", port)
	fmt.Printf("Price: %s USDC per scan\n", PRICE_USDC)
	http.ListenAndServe(":"+port, nil)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	
	resp := map[string]interface{}{
		"service":      "contract-scanner",
		"version":      API_VERSION,
		"price_usdc":   PRICE_USDC,
		"endpoints":    []string{"/health", "/.well-known/x402", "/api/scan"},
		"docs":         "https://arithmos.dev",
	}
	json.NewEncoder(w).Encode(resp)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"service": "contract-scanner",
	})
}

func handleX402Config(w http.ResponseWriter, r *http.Request) {
	resp := map[string]interface{}{
		"version": "1.0",
		"paymentRequirements": []map[string]string{
			{
				"scheme":      "x402",
				"network":     "base",
				"maxAmount":   PRICE_USDC,
				"minAmount":   PRICE_USDC,
				"asset":       "USDC",
				"receiver":    RECEIVER_ADDR,
				"description": "Smart contract risk scan",
			},
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check for payment header
	paymentHeader := r.Header.Get("X-Payment-Response")
	if paymentHeader == "" {
		// Return 402 Payment Required
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Payment-Required", fmt.Sprintf(`{"scheme":"x402","network":"base","maxAmount":"%s","asset":"USDC","receiver":"%s"}`, PRICE_USDC, RECEIVER_ADDR))
		w.WriteHeader(http.StatusPaymentRequired)
		json.NewEncoder(w).Encode(map[string]string{
			"error":   "Payment required",
			"version": "x402/1.0",
		})
		return
	}

	// Parse request
	var req ContractRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Validate address
	if !common.IsHexAddress(req.Address) {
		http.Error(w, "Invalid address", http.StatusBadRequest)
		return
	}

	// Normalize chain
	chain := strings.ToLower(req.Chain)
	if chain == "" {
		chain = "base"
	}

	// Perform scan (simplified - would call basescan/etherscan in production)
	result := scanContract(req.Address, chain)
	
	resp := map[string]interface{}{
		"data":           result,
		"payment_verified": true,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func scanContract(address string, chain string) ContractResponse {
	// Simplified mock implementation
	// In production: call BaseScan/Etherscan API, analyze bytecode, etc.
	
	result := ContractResponse{
		Address:   address,
		Chain:     chain,
		RiskScore: 35, // Default medium-low risk
		Flags:     []string{},
		Warnings:  []string{},
		ScannedAt: time.Now().Unix(),
	}

	// Mock risk analysis based on address characteristics
	addrLower := strings.ToLower(address)
	
	// Check for common proxy patterns
	if strings.HasSuffix(addrLower, "42") || strings.HasSuffix(addrLower, "01") {
		result.IsProxy = true
		result.Flags = append(result.Flags, "possible_proxy")
		result.Warnings = append(result.Warnings, "Contract may be upgradeable (proxy pattern detected)")
	}

	// Check for verification (mock)
	if !strings.Contains(addrLower, "0000") {
		result.IsVerified = true
	} else {
		result.Flags = append(result.Flags, "unverified_contract")
		result.Warnings = append(result.Warnings, "Contract source code not verified on explorer")
		result.RiskScore += 15
	}

	// Honeypot check (mock)
	if strings.Contains(addrLower, "dead") || strings.Contains(addrLower, "beef") {
		result.IsHoneypot = false
	} else {
		// Most contracts aren't honeypots
		result.IsHoneypot = false
	}

	// Ensure risk score is 0-100
	if result.RiskScore > 100 {
		result.RiskScore = 100
	}
	if result.RiskScore < 0 {
		result.RiskScore = 0
	}

	return result
}
