package lambda

import (
	"context"
	"encoding/json"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	brt "github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"os"
)

// Req Bedrockへのリクエスト情報
type Req struct {
	Message string        `json:"message"`
	Prev    []ChatMessage `json:"prev,omitempty"` // 会話履歴
}

// ChatMessage Bedrock送信メッセージ
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Resp Bedrockからの回答
type Resp struct {
	Answer string `json:"answer"`
}

func handler(ctx context.Context, e events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var req Req
	_ = json.Unmarshal([]byte(e.Body), &req)
	if req.Message == "" {
		return events.APIGatewayProxyResponse{StatusCode: 400, Body: `{"error":"message required"}`}, nil
	}

	// SDK Client
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500, Body: `{"error":"config"}`}, nil
	}
	client := brt.NewFromConfig(cfg)

	// Message
	var msgs []types.Message
	for _, m := range req.Prev {
		mes := &types.ContentBlockMemberText{Value: m.Content}
		msgs = append(msgs, types.Message{
			Role:    types.ConversationRole(m.Role),
			Content: []types.ContentBlock{mes},
		})
	}
	content := &types.ContentBlockMemberText{Value: req.Message}
	msgs = append(msgs, types.Message{
		Role:    types.ConversationRoleUser,
		Content: []types.ContentBlock{content},
	})

	// Message Exe
	out, err := client.Converse(ctx, &brt.ConverseInput{
		// 追加パラメータ（maxTokens等）はモデル固有の "additionalModelRequestFields" に渡せる
		ModelId:  aws.String(os.Getenv("MODEL_ID")), // 例: anthropic.claude-3-5-sonnet-20240620-v1:0
		Messages: msgs,
	})
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500, Body: `{"error":"bedrock"}`}, nil
	}

	// Response AI Agent Text
	msgOut, ok := out.Output.(*types.ConverseOutputMemberMessage)
	if !ok || len(msgOut.Value.Content) == 0 {
		return events.APIGatewayProxyResponse{StatusCode: 500, Body: `{"error":"unexpected output"}`}, nil
	}

	textBlock, ok := msgOut.Value.Content[0].(*types.ContentBlockMemberText)
	if !ok {
		return events.APIGatewayProxyResponse{StatusCode: 500, Body: `{"error":"no text block"}`}, nil
	}
	answer := textBlock.Value

	b, _ := json.Marshal(Resp{Answer: answer})
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(b),
	}, nil
}
