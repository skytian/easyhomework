package service

import (
	"fmt"
	"strings"
	"time"
)

type AIService struct {
	apiKey string
}

func NewAIService(apiKey string) *AIService {
	return &AIService{
		apiKey: apiKey,
	}
}

type GenerateHomeworkRequest struct {
	Message string `json:"message"`
	Context string `json:"context"`
}

type GenerateHomeworkResponse struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Subject     string   `json:"subject"`
	Suggestions []string `json:"suggestions"`
}

func (s *AIService) GenerateHomework(req *GenerateHomeworkRequest) (*GenerateHomeworkResponse, error) {
	if s.apiKey == "" {
		return nil, fmt.Errorf("AI API key not configured")
	}

	// 这里应该调用实际的AI API（如OpenAI）
	// 由于简化实现，我们返回一个基于关键词的模拟响应
	return s.generateMockResponse(req.Message), nil
}

func (s *AIService) generateMockResponse(message string) *GenerateHomeworkResponse {
	message = strings.ToLower(message)

	// 简单的关键词匹配来生成作业
	if strings.Contains(message, "数学") || strings.Contains(message, "math") {
		return &GenerateHomeworkResponse{
			Title:       "数学练习题",
			Description: "完成课本第三章的练习题，注意计算步骤和公式运用。请认真检查答案，确保计算准确。",
			Subject:     "数学",
			Suggestions: []string{
				"可以增加一些应用题来提高实际问题解决能力",
				"建议设置不同难度等级",
				"可以添加计算器使用规范",
			},
		}
	}

	if strings.Contains(message, "英语") || strings.Contains(message, "english") {
		return &GenerateHomeworkResponse{
			Title:       "英语单词学习",
			Description: "背诵本单元的新单词，并用每个单词造句。注意发音和拼写，准备明天的听写测试。",
			Subject:     "英语",
			Suggestions: []string{
				"可以添加单词发音练习",
				"建议增加语法练习",
				"可以设置口语对话练习",
			},
		}
	}

	if strings.Contains(message, "语文") || strings.Contains(message, "chinese") {
		return &GenerateHomeworkResponse{
			Title:       "语文阅读与写作",
			Description: "阅读指定文章并写读后感，不少于300字。注意语言表达和逻辑结构，体现个人思考。",
			Subject:     "语文",
			Suggestions: []string{
				"可以增加古诗词背诵",
				"建议添加字词练习",
				"可以设置书法练习",
			},
		}
	}

	if strings.Contains(message, "科学") || strings.Contains(message, "science") {
		return &GenerateHomeworkResponse{
			Title:       "科学观察实验",
			Description: "观察植物生长过程，记录一周的变化情况。包括测量高度、观察叶子变化、记录天气影响等。",
			Subject:     "科学",
			Suggestions: []string{
				"可以增加实验假设环节",
				"建议添加数据分析",
				"可以设置对比实验",
			},
		}
	}

	// 默认通用作业
	return &GenerateHomeworkResponse{
		Title:       "学习任务",
		Description: fmt.Sprintf("根据您的要求：%s，请完成相关的学习任务。注意认真完成，按时提交。", message),
		Subject:     "综合",
		Suggestions: []string{
			"建议明确具体的学习目标",
			"可以设置分阶段完成计划",
			"建议增加自我评估环节",
		},
	}
}

func (s *AIService) AnalyzeHomework(content string) (map[string]interface{}, error) {
	if s.apiKey == "" {
		return nil, fmt.Errorf("AI API key not configured")
	}

	// 这里应该调用实际的AI API来分析作业内容
	// 由于简化实现，我们返回一个模拟的分析结果
	analysis := map[string]interface{}{
		"difficulty":     "medium",
		"estimated_time": "30-45 minutes",
		"keywords":       []string{"学习", "练习", "完成"},
		"suggestions":    []string{"内容清晰", "目标明确", "难度适中"},
		"analyzed_at":    time.Now().Format(time.RFC3339),
	}

	return analysis, nil
}
