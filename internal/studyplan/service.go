package studyplan

import "context"

type AnalyzerPlanner interface {
	AnalyzeProfile(ctx context.Context, profile Profile) (string, error)
	GeneratePlan(ctx context.Context, profile Profile, analysis string) (Plan, error)
	GeneratePretest(ctx context.Context, profile Profile, analysis string, count int) (Pretest, error)
	GenerateKnowledgeQuiz(ctx context.Context, profile Profile, analysis, knowledgePoint string, count int) (KnowledgeQuiz, error)
	GenerateKnowledgeExplanation(ctx context.Context, profile Profile, analysis, knowledgePoint string) (string, error)
	GenerateKnowledgeMindMap(ctx context.Context, knowledgePoint, explanationMarkdown string) (MindMap, error)
}

// Service coordinates analysis and plan generation.
type Service struct {
	client AnalyzerPlanner
}

func NewService(client AnalyzerPlanner) *Service {
	return &Service{client: client}
}

func (s *Service) AnalyzeProfile(ctx context.Context, profile Profile) (string, error) {
	return s.client.AnalyzeProfile(ctx, profile)
}

func (s *Service) GeneratePlan(ctx context.Context, profile Profile, analysis string) (Plan, error) {
	return s.client.GeneratePlan(ctx, profile, analysis)
}

func (s *Service) GeneratePretest(ctx context.Context, profile Profile, analysis string, count int) (Pretest, error) {
	return s.client.GeneratePretest(ctx, profile, analysis, count)
}

func (s *Service) GenerateKnowledgeQuiz(ctx context.Context, profile Profile, analysis, knowledgePoint string, count int) (KnowledgeQuiz, error) {
	return s.client.GenerateKnowledgeQuiz(ctx, profile, analysis, knowledgePoint, count)
}

func (s *Service) GenerateKnowledgeExplanation(ctx context.Context, profile Profile, analysis, knowledgePoint string) (string, error) {
	return s.client.GenerateKnowledgeExplanation(ctx, profile, analysis, knowledgePoint)
}

func (s *Service) GenerateKnowledgeMindMap(ctx context.Context, knowledgePoint, explanationMarkdown string) (MindMap, error) {
	return s.client.GenerateKnowledgeMindMap(ctx, knowledgePoint, explanationMarkdown)
}
