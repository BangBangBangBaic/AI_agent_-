package handler

import (
	"AI/AI_tool"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
)

var client *openai.Client

func getClient() *openai.Client {
	if client == nil {
		config := openai.DefaultConfig(os.Getenv("API_KEY"))
		config.BaseURL = os.Getenv("API_BASE_URL")
		client = openai.NewClientWithConfig(config)
	}
	return client
}

type ToolHandler func(args map[string]string) string

func AIChatHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Message string `json:"message"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		// === 3. 设置 System Prompt ===
		// 关键点：告诉 AI 它是一个高级工程师，并且要它只在必要时才写代码
		messages := []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: "你是一个资深的程序员，擅长C，Java，Python，GO，React，TS，你很听用户的话，而且你喜欢一步一步来，把思考结果告诉用户，然后帮用户写代码。你可以使用 write_file 创建新文件，使用 read_file 读取已有代码进行修改。所有操作都在 workspace 目录下进行。",
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: req.Message,
			},
		}

		// === 4. 定义工具 Schema ===
		tools := []openai.Tool{
			{
				Type: openai.ToolTypeFunction,
				Function: &openai.FunctionDefinition{
					Name:        "write_file",
					Description: "Create or overwrite a file with code content",
					Parameters: jsonschema.Definition{
						Type: jsonschema.Object,
						Properties: map[string]jsonschema.Definition{
							"filename": {Type: jsonschema.String, Description: "e.g. main.go"},
							"content":  {Type: jsonschema.String, Description: "The full code content"},
						},
						Required: []string{"filename", "content"},
					},
				},
			},
			{
				Type: openai.ToolTypeFunction,
				Function: &openai.FunctionDefinition{
					Name:        "read_file",
					Description: "Read the content of a file",
					Parameters: jsonschema.Definition{
						Type: jsonschema.Object,
						Properties: map[string]jsonschema.Definition{
							"filename": {Type: jsonschema.String},
						},
						Required: []string{"filename"},
					},
				},
			},
		}

		// === 5. ReAct 循环 ===
		// 这里设置最大循环次数为 5，防止 AI 死循环
		for i := 0; i < 5; i++ {
			resp, err := getClient().CreateChatCompletion(
				context.Background(),
				openai.ChatCompletionRequest{
					Model:    "Qwen/Qwen2.5-7B-Instruct",
					Messages: messages,
					Tools:    tools,
				},
			)
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}

			msg := resp.Choices[0].Message
			messages = append(messages, msg) // 记住 AI 的回复

			// 如果 AI 没有调用工具，说明它话说完了，直接返回给前端
			if len(msg.ToolCalls) == 0 {
				c.JSON(200, gin.H{"reply": msg.Content})
				return
			}

			// 如果 AI 决定调用工具
			for _, toolCall := range msg.ToolCalls {
				var result string
				var args map[string]string
				_ = json.Unmarshal([]byte(toolCall.Function.Arguments), &args)

				fmt.Printf(">> Agent 操作: %s -> %s\n", toolCall.Function.Name, args["filename"])

				if toolCall.Function.Name == "write_file" {
					result = AI_tool.WriteFile(args["filename"], args["content"])
				} else if toolCall.Function.Name == "read_file" {
					result = AI_tool.ReadFile(args["filename"])
				}

				// 把执行结果喂回给 AI
				messages = append(messages, openai.ChatCompletionMessage{
					Role:       openai.ChatMessageRoleTool,
					Content:    result,
					ToolCallID: toolCall.ID,
				})
			}
			// 循环继续... AI 会看到结果，然后决定下一步
		}
	}
}
