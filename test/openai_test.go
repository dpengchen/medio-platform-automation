package test

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func TestOpenai(t *testing.T) {
	client := openai.NewClient(
		option.WithBaseURL("https://api.deepseek.com"),
		option.WithAPIKey("sk-8c46c18c8b094de48df39f89dcfd5204"),
	)

	res, err := client.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
		Model: "deepseek-v4-flash",
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage("你是谁什么大模型？你可以干什么"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	content := res.Choices[0].Message.Content
	log.Println(content)

}

func TestDateAfter(t *testing.T) {
	parse, _ := time.Parse("2006-01-02 15:04:05", "2026-06-05 00:00:00")
	unix := time.Now().Unix()

	log.Println(unix > parse.Unix())

}
