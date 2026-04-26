package integrations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

func ExtractResumeData(text string) (string, error) {

	apiKey := os.Getenv("OPENAI_API_KEY")

	prompt := `
Extract the following details from the resume:

- Full Name
- Email
- Phone Number
- Skills (array)
- Total Experience (in years)
- Education
- Projects

Return ONLY valid JSON in this format:

{
  "name": "",
  "email": "",
  "phone": "",
  "skills": [],
  "experience": "",
  "education": [],
  "projects": []
}

Resume Text:
` + text

	reqBody := OpenAIRequest{
		Model: "gpt-4o-mini",
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonData, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	fmt.Println("RAW RESPONSE:", string(body))

	// 🔥 Check if API returned error
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("openai error: %s", string(body))
	}

	var aiResp OpenAIResponse
	err = json.Unmarshal(body, &aiResp)
	if err != nil {
		return "", fmt.Errorf("failed to parse response: %s", string(body))
	}

	if len(aiResp.Choices) == 0 {
		return "", fmt.Errorf("no choices returned: %s", string(body))
	}

	return aiResp.Choices[0].Message.Content, nil
}
