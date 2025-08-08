package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
)

// NIP-86 request structure
type Nip86Request struct {
	Method string   `json:"method"`
	Params []string `json:"params"`
}

func main() {
	// Parse command line arguments
	method := flag.String("method", "supportedmethods", "NIP-86 method to call")
	param1 := flag.String("param1", "", "First parameter (optional)")
	param2 := flag.String("param2", "", "Second parameter (optional)")
	baseURL := flag.String("url", "http://localhost:3000", "Base URL of your API")
	flag.Parse()
	sk := ""

	// Check for environment variable if command line args are not provided
	envSecretKey := os.Getenv("NOSTR_SECRET_KEY")
	if envSecretKey == "" {
		fmt.Println("Error: Private key is required. set NOSTR_SECRET_KEY environment variable.")
		os.Exit(1)
	}

	// Try to parse the environment variable as nsec first
	prefix, value, err := nip19.Decode(envSecretKey)
	if err == nil && prefix == "nsec" {
		sk = value.(string)
	} else {
		// If not nsec, treat as hex
		sk = envSecretKey
	}

	// Create the NIP-86 request
	params := []string{}
	if *param1 != "" {
		params = append(params, *param1)
	}
	if *param2 != "" {
		params = append(params, *param2)
	}

	nip86Request := Nip86Request{
		Method: *method,
		Params: params,
	}

	// Convert request to JSON
	requestJSON, err := json.Marshal(nip86Request)
	if err != nil {
		fmt.Printf("Error marshaling request: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Request JSON: %s\n", string(requestJSON))

	// Base64 encode the request for the payload tag
	payload := base64.StdEncoding.EncodeToString(requestJSON)

	// Create the NIP-98 event
	apiURL := *baseURL

	event := nostr.Event{
		Kind:      27235, // NIP-98 kind
		CreatedAt: nostr.Now(),
		Tags: nostr.Tags{
			{"u", apiURL},
			{"method", "POST"},
			{"payload", payload},
		},
		Content: "",
	}

	// Sign the event
	err = event.Sign(sk)
	if err != nil {
		fmt.Printf("Error signing event: %v\n", err)
		os.Exit(1)
	}

	// Serialize the event to JSON
	eventJSON, err := json.Marshal(event)
	if err != nil {
		fmt.Printf("Error marshaling event: %v\n", err)
		os.Exit(1)
	}

	// Base64 encode the event for the Authorization header
	authHeader := base64.StdEncoding.EncodeToString(eventJSON)

	// Make the HTTP request
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(requestJSON))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		os.Exit(1)
	}

	req.Header.Set("Accept", "application/nostr+json+rpc")
	//req.Header.Set("Content-Type", "application/nostr+json+rpc")
	req.Header.Set("Authorization", "Nostr "+authHeader)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	// Read and print the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Response: %s\n", string(body))

	// Pretty print the JSON response if possible
	var prettyJSON bytes.Buffer
	err = json.Indent(&prettyJSON, body, "", "  ")
	if err == nil {
		fmt.Printf("\nPretty Response:\n%s\n", prettyJSON.String())
	}
}
