package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type GeminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func main() {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		fmt.Println("CRITICAL ERROR: GEMINI_API_KEY environment variable is empty.")
		return
	}

	userInput := "Hello!"
	if len(os.Args) > 1 {
		userInput = os.Args[1]
	}

	jsonData := map[string]interface{}{
		"contents": []interface{}{
			map[string]interface{}{
				"parts": []interface{}{
					map[string]string{"text": userInput},
				},
			},
		},
	}

	jsonValue, _ := json.Marshal(jsonData)
	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-pro:generateContent?key=" + apiKey

	fmt.Println("--- Sending Request to Gemini ---")
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonValue))
	if err != nil {
		fmt.Printf("Network Error: %s\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("API Error (Status %d): %s\n", resp.StatusCode, string(body))
		return
	}

	var result GeminiResponse
	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Printf("JSON Parsing Error: %s\n", err)
		return
	}

	if len(result.Candidates) > 0 && len(result.Candidates[0].Content.Parts) > 0 {
		fmt.Println("\nRESULT FROM GEMINI:")
		fmt.Println(result.Candidates[0].Content.Parts[0].Text)
	} else {
		fmt.Println("Success, but no content was returned in the response.")
		fmt.Println("Raw Response:", string(body))
	}
}
