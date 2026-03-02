package api

import (
	"net/http"

	"llm4edu/goagents/internal/studyplan"
)

// Server wires HTTP handlers for LLM-backed generation endpoints.
type Server struct {
	service *studyplan.Service
	pretest PretestLimits
}

type PretestLimits struct {
	DefaultCount int
	MaxCount     int
}

func NewServer(service *studyplan.Service, pretest PretestLimits) *Server {
	return &Server{service: service, pretest: pretest}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/studyplan", s.handleStudyPlan)
	mux.HandleFunc("/pretest", s.handlePretest)
	mux.HandleFunc("/knowledge-quiz", s.handleKnowledgeQuiz)
	mux.HandleFunc("/knowledge-explanation", s.handleKnowledgeExplanation)
	return mux
}
