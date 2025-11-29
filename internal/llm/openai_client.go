package llm

import (
	"context"
	"errors"
	"fmt"
	"llmgateway/internal/models"

	"github.com/sashabaranov/go-openai"
)

const HebrewInTranslitTranslatePrompt = "You are a translator from Hebrew to Russian. It is transliteration. You only need to return words/words in Hebrew. Return valid JSON: %s \n If the Hebrew word does not exist in Hebrew, return the same JSON with empty fields"
const HebrewTranslatePrompt = "This is the Hebrew word (or several words). You only need to translate this words/words to Russian. Return valid JSON: %s \n If the Hebrew word does not exist in Hebrew, return the same JSON with empty fields"
const RussianToHebrewTranslatePrompt = "This is a Russian word (or several words). You need to translate it to Hebrew and provide transliteration. Return valid JSON: %s \n If the Hebrew word does not exist in Hebrew, return the same JSON with empty fields"

const OutputFormat = "{\n\"wordInHebrew\": <recognized_word>, \n\"wordInHebrewTranslit\": <world in hebrew in transliteration>,\n\"wordInRussian\": <translated to russian word>\n}"

type OpenAIClient struct {
	client *openai.Client
}

func NewOpenAIClient(apiKey string) *OpenAIClient {
	return &OpenAIClient{
		client: openai.NewClient(apiKey),
	}
}

func (c *OpenAIClient) Translate(ctx context.Context, translateRequest models.TranslateRequest) (string, error) {
	systemPrompt, err := createSystemPrompt(translateRequest)
	if err != nil {
		return "", err
	}

	ask, err := c.Ask(ctx, translateRequest.SourceText, systemPrompt)
	if err != nil {
		return "", err
	}
	return ask, nil
}

func createSystemPrompt(request models.TranslateRequest) (string, error) {
	switch request.Mode {
	case "TRANSLIT":
		return fmt.Sprintf(HebrewInTranslitTranslatePrompt, OutputFormat), nil
	case "TRANSLATION":
		if request.SourceLang == "HE" {
			return fmt.Sprintf(HebrewTranslatePrompt, OutputFormat), nil
		}
		if request.SourceLang == "RU" {
			return fmt.Sprintf(RussianToHebrewTranslatePrompt, OutputFormat), nil
		}
	default:
		return "", errors.New(fmt.Sprintf("Could not crete system prompt for translate request: %s", request))
	}
	return "", errors.New(fmt.Sprintf("Could not create system prompt for translate request: %s", request))
}

func (c *OpenAIClient) Ask(ctx context.Context, prompt string, systemPrompt string) (string, error) {
	resp, err := c.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: "gpt-4.1-nano",
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: systemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
		},
	)
	if err != nil {
		return "", errors.New(err.Error())
	}

	if len(resp.Choices) == 0 {
		return "", errors.New("no response choices available from OpenAI")
	}

	return resp.Choices[0].Message.Content, nil
}
