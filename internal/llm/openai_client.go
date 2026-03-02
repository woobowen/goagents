package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/shared"

	"llm4edu/goagents/internal/studyplan"
)

// OpenAIClient implements analysis and plan generation using the OpenAI SDK.
type OpenAIClient struct {
	client      openai.Client
	model       string
	temperature float64
	defaults    studyplan.Defaults
}

func NewOpenAIClient(apiKey, baseURL, model string, temperature float64, defaults studyplan.Defaults) (*OpenAIClient, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("OPENAI_API_KEY is required")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("OPENAI_MODEL is required")
	}

	options := []option.RequestOption{option.WithAPIKey(apiKey)}
	if strings.TrimSpace(baseURL) != "" {
		options = append(options, option.WithBaseURL(baseURL))
	}

	return &OpenAIClient{
		client:      openai.NewClient(options...),
		model:       model,
		temperature: temperature,
		defaults:    defaults,
	}, nil
}

func (c *OpenAIClient) AnalyzeProfile(ctx context.Context, profile studyplan.Profile) (string, error) {
	normalized := studyplan.NormalizeProfile(profile, c.defaults)
	payload, err := json.Marshal(normalized)
	if err != nil {
		return "", fmt.Errorf("marshal profile: %w", err)
	}

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(analysisSystemPrompt),
		openai.UserMessage("Learner profile JSON:\n" + string(payload)),
	}

	return c.chatCompletion(ctx, messages, nil)
}

func (c *OpenAIClient) GeneratePlan(ctx context.Context, profile studyplan.Profile, analysis string) (studyplan.Plan, error) {
	normalized := studyplan.NormalizeProfile(profile, c.defaults)
	payload, err := json.Marshal(normalized)
	if err != nil {
		return studyplan.Plan{}, fmt.Errorf("marshal profile: %w", err)
	}

	userMessage := fmt.Sprintf("Learner profile JSON:\n%s\nAnalysis notes:\n%s", string(payload), analysis)
	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(planSystemPrompt),
		openai.UserMessage(userMessage),
	}

	content, err := c.chatCompletionWithSchema(ctx, messages, planSchema(), fallbackJSONObject)
	if err != nil {
		return studyplan.Plan{}, err
	}

	plan, err := decodePlan(content)
	if err != nil {
		return studyplan.Plan{}, err
	}

	return plan, nil
}

func (c *OpenAIClient) GeneratePretest(ctx context.Context, profile studyplan.Profile, analysis string, count int) (studyplan.Pretest, error) {
	normalized := studyplan.NormalizeProfile(profile, c.defaults)
	payload, err := json.Marshal(normalized)
	if err != nil {
		return studyplan.Pretest{}, fmt.Errorf("marshal profile: %w", err)
	}

	userMessage := fmt.Sprintf(
		"Learner profile JSON:\n%s\nAnalysis notes:\n%s\n[CRITICAL INSTRUCTION]: DO NOT output a fixed number of questions. You MUST dynamically generate between 10 to 40 questions based strictly on the user's learning targets and mastered knowledge provided in the profile.",
		string(payload),
		analysis,
	)

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(pretestSystemPrompt),
		openai.UserMessage(userMessage),
	}

	content, err := c.chatCompletionWithSchema(ctx, messages, pretestSchema(count), fallbackNone)
	if err != nil {
		return studyplan.Pretest{}, err
	}

	pretest, err := decodePretest(content)
	if err != nil {
		return studyplan.Pretest{}, err
	}

	return pretest, nil
}

func (c *OpenAIClient) GenerateKnowledgeQuiz(ctx context.Context, profile studyplan.Profile, analysis, knowledgePoint string, count int) (studyplan.KnowledgeQuiz, error) {
	normalized := studyplan.NormalizeProfile(profile, c.defaults)
	payload, err := json.Marshal(normalized)
	if err != nil {
		return studyplan.KnowledgeQuiz{}, fmt.Errorf("marshal profile: %w", err)
	}

	userMessage := fmt.Sprintf(
		"Knowledge point: %s\nLearner profile JSON:\n%s\nAnalysis notes:\n%s\nQuestion count: %d",
		knowledgePoint,
		string(payload),
		analysis,
		count,
	)

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(knowledgeQuizSystemPrompt),
		openai.UserMessage(userMessage),
	}

	content, err := c.chatCompletionWithSchema(ctx, messages, pretestSchema(count), fallbackNone)
	if err != nil {
		return studyplan.KnowledgeQuiz{}, err
	}

	pretest, err := decodePretest(content)
	if err != nil {
		return studyplan.KnowledgeQuiz{}, err
	}

	quiz := studyplan.KnowledgeQuiz{
		KnowledgePoint: knowledgePoint,
		Questions:      pretest.Questions,
	}

	return quiz, nil
}

func (c *OpenAIClient) GenerateKnowledgeExplanation(ctx context.Context, profile studyplan.Profile, analysis, knowledgePoint string) (string, error) {
	normalized := studyplan.NormalizeProfile(profile, c.defaults)
	payload, err := json.Marshal(normalized)
	if err != nil {
		return "", fmt.Errorf("marshal profile: %w", err)
	}

	userMessage := fmt.Sprintf(
		"Knowledge point: %s\nLearner profile JSON:\n%s\nAnalysis notes:\n%s",
		knowledgePoint,
		string(payload),
		analysis,
	)

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(knowledgeExplanationSystemPrompt),
		openai.UserMessage(userMessage),
	}

	content, err := c.chatCompletion(ctx, messages, nil)
	if err != nil {
		return "", err
	}

	markdown := strings.TrimSpace(content)
	if markdown == "" {
		return "", errors.New("knowledge explanation is empty")
	}

	return markdown, nil
}

func (c *OpenAIClient) GenerateKnowledgeMindMap(ctx context.Context, knowledgePoint, explanationMarkdown string) (studyplan.MindMap, error) {
	userMessage := fmt.Sprintf(
		"Knowledge point: %s\nExplanation Markdown:\n%s",
		knowledgePoint,
		explanationMarkdown,
	)

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(knowledgeMindMapSystemPrompt),
		openai.UserMessage(userMessage),
	}

	content, err := c.chatCompletionWithSchema(ctx, messages, knowledgeMindMapSchema(), fallbackJSONObject)
	if err != nil {
		return studyplan.MindMap{}, err
	}

	mindMap, err := decodeKnowledgeMindMap(content)
	if err != nil {
		return studyplan.MindMap{}, fmt.Errorf("decode mind map: %w; raw_response=%s", err, truncateForLog(content, 1024))
	}

	return mindMap, nil
}

func truncateForLog(input string, limit int) string {
	clean := strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(strings.TrimSpace(input))
	if limit <= 0 {
		return ""
	}

	runes := []rune(clean)
	if len(runes) <= limit {
		return clean
	}

	return string(runes[:limit]) + "...(truncated)"
}

func decodePlan(content string) (studyplan.Plan, error) {
	clean := extractJSONObject(content)
	var plan studyplan.Plan
	if err := json.Unmarshal([]byte(clean), &plan); err != nil {
		return studyplan.Plan{}, fmt.Errorf("parse plan JSON: %w", err)
	}

	if len(plan.Stages) == 0 {
		return studyplan.Plan{}, errors.New("plan contains no stages")
	}
	for i, stage := range plan.Stages {
		if strings.TrimSpace(stage.StageName) == "" {
			return studyplan.Plan{}, fmt.Errorf("stage %d missing stage_name", i+1)
		}
		if len(stage.KnowledgePoints) == 0 {
			return studyplan.Plan{}, fmt.Errorf("stage %d missing knowledge_points", i+1)
		}
	}

	return plan, nil
}

func decodePretest(content string) (studyplan.Pretest, error) {
	pretest, err := decodePretestFromObject(content)
	if err != nil {
		return studyplan.Pretest{}, err
	}

	if len(pretest.Questions) == 0 {
		return studyplan.Pretest{}, errors.New("pretest contains no questions")
	}

	for i, q := range pretest.Questions {
		if strings.TrimSpace(q.Stem) == "" {
			return studyplan.Pretest{}, fmt.Errorf("question %d missing stem", i+1)
		}
		if len(q.Options) == 0 {
			return studyplan.Pretest{}, fmt.Errorf("question %d missing options", i+1)
		}
		if strings.TrimSpace(q.Answer) == "" {
			return studyplan.Pretest{}, fmt.Errorf("question %d missing answer", i+1)
		}
	}

	return pretest, nil
}

func decodePretestFromObject(content string) (studyplan.Pretest, error) {
	clean := extractJSONObject(content)
	var pretest studyplan.Pretest
	if err := json.Unmarshal([]byte(clean), &pretest); err != nil {
		return studyplan.Pretest{}, fmt.Errorf("parse pretest JSON object: %w", err)
	}
	return pretest, nil
}

func decodeKnowledgeMindMap(content string) (studyplan.MindMap, error) {
	clean := extractJSONObject(content)
	var mindMap studyplan.MindMap
	if err := json.Unmarshal([]byte(clean), &mindMap); err != nil {
		return studyplan.MindMap{}, fmt.Errorf("parse mind map JSON: %w", err)
	}

	if strings.TrimSpace(mindMap.RootTopic) == "" {
		return studyplan.MindMap{}, errors.New("mind map missing root_topic")
	}
	if len(mindMap.MainBranches) == 0 {
		return studyplan.MindMap{}, errors.New("mind map missing main_branches")
	}

	for i, branch := range mindMap.MainBranches {
		if strings.TrimSpace(branch.Title) == "" {
			return studyplan.MindMap{}, fmt.Errorf("branch %d missing title", i+1)
		}
		if strings.TrimSpace(branch.Summary) == "" {
			return studyplan.MindMap{}, fmt.Errorf("branch %d missing summary", i+1)
		}
		if len(branch.SubTopics) == 0 {
			return studyplan.MindMap{}, fmt.Errorf("branch %d missing sub_topics", i+1)
		}
	}

	return mindMap, nil
}

func extractJSONObject(content string) string {
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start == -1 || end == -1 || end <= start {
		return content
	}
	return content[start : end+1]
}

type schemaFallback int

const (
	fallbackNone schemaFallback = iota
	fallbackJSONObject
)

func (c *OpenAIClient) chatCompletionWithSchema(ctx context.Context, messages []openai.ChatCompletionMessageParamUnion, schema shared.ResponseFormatJSONSchemaJSONSchemaParam, fallback schemaFallback) (string, error) {
	format := openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONSchema: openai.Ptr(shared.ResponseFormatJSONSchemaParam{JSONSchema: schema}),
	}

	content, err := c.chatCompletion(ctx, messages, &format)
	if err == nil {
		return content, nil
	}
	if !isStructuredOutputUnsupported(err) {
		return "", err
	}

	switch fallback {
	case fallbackJSONObject:
		fallbackFormat := openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONObject: openai.Ptr(shared.NewResponseFormatJSONObjectParam()),
		}
		content, fallbackErr := c.chatCompletion(ctx, messages, &fallbackFormat)
		if fallbackErr != nil {
			return "", fmt.Errorf("structured output request failed and json_object fallback failed: %w", fallbackErr)
		}
		return content, nil
	case fallbackNone:
		content, fallbackErr := c.chatCompletion(ctx, messages, nil)
		if fallbackErr != nil {
			return "", fmt.Errorf("structured output request failed and plain completion fallback failed: %w", fallbackErr)
		}
		return content, nil
	default:
		return "", err
	}
}

func (c *OpenAIClient) chatCompletion(ctx context.Context, messages []openai.ChatCompletionMessageParamUnion, responseFormat *openai.ChatCompletionNewParamsResponseFormatUnion) (string, error) {
	params := openai.ChatCompletionNewParams{
		Model:       openai.ChatModel(c.model),
		Messages:    messages,
		Temperature: openai.Float(c.temperature),
	}
	if responseFormat != nil {
		params.ResponseFormat = *responseFormat
	}

	resp, err := c.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return "", fmt.Errorf("openai request: %w", err)
	}

	if resp == nil || len(resp.Choices) == 0 {
		return "", errors.New("openai response missing choices")
	}

	choice := resp.Choices[0]
	content := strings.TrimSpace(choice.Message.Content)
	if content == "" {
		if refusal := strings.TrimSpace(choice.Message.Refusal); refusal != "" {
			return "", fmt.Errorf("openai refused request: %s", refusal)
		}
		return "", errors.New("openai response content is empty")
	}

	return content, nil
}

func isStructuredOutputUnsupported(err error) bool {
	if err == nil {
		return false
	}

	message := strings.ToLower(err.Error())
	mentionsResponseFormat := strings.Contains(message, "response_format") || strings.Contains(message, "json_schema")
	if !mentionsResponseFormat {
		return false
	}

	unsupportedHints := []string{
		"not support",
		"unsupported",
		"not available",
		"invalid schema",
		"schema must",
		"unknown parameter",
		"not one of",
	}

	for _, hint := range unsupportedHints {
		if strings.Contains(message, hint) {
			return true
		}
	}

	return false
}
