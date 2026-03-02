package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"llm4edu/goagents/internal/studyplan"
)

const maxRequestBytes = 1 << 20

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) handleStudyPlan(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		logRequestError(r, "streaming_check", newAPIError(errStreamingMissing))
		writeError(w, http.StatusInternalServerError, newAPIError(errStreamingMissing))
		return
	}

	headers := w.Header()
	headers.Set("Content-Type", "text/event-stream")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("Connection", "keep-alive")
	headers.Set("X-Accel-Buffering", "no")

	if r.Method != http.MethodPost {
		logRequestError(r, "method_check", newAPIError(errMethodNotAllowed))
		_ = writeSSEEvent(w, "error", errorPayload(newAPIError(errMethodNotAllowed)))
		flusher.Flush()
		return
	}

	profile, err := decodeProfile(w, r)
	if err != nil {
		logRequestError(r, "decode_profile", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	if err := validateProfile(profile); err != nil {
		logRequestError(r, "validate_profile", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	analysisID := uuid.NewString()

	if err := writeSSEEvent(w, "running", runningPayload(msgAnalysisRunning, analysisID)); err != nil {
		return
	}
	flusher.Flush()

	analysis, err := s.service.AnalyzeProfile(r.Context(), profile)
	if err != nil {
		logRequestError(r, "analyze_profile", err)
		_ = writeSSEEvent(w, "failed", failedPayload(analysisID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgAnalysisFinished, analysisID))
	flusher.Flush()

	planID := uuid.NewString()

	if err := writeSSEEvent(w, "running", runningPayload(msgPlanRunning, planID)); err != nil {
		return
	}
	flusher.Flush()

	plan, err := s.service.GeneratePlan(r.Context(), profile, analysis)
	if err != nil {
		logRequestError(r, "generate_plan", err)
		_ = writeSSEEvent(w, "failed", failedPayload(planID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgPlanFinished, planID))
	_ = writeSSEEvent(w, "result", resultPayload(msgPlanFinished, plan))
	flusher.Flush()
}

func (s *Server) handlePretest(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		logRequestError(r, "streaming_check", newAPIError(errStreamingMissing))
		writeError(w, http.StatusInternalServerError, newAPIError(errStreamingMissing))
		return
	}

	headers := w.Header()
	headers.Set("Content-Type", "text/event-stream")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("Connection", "keep-alive")
	headers.Set("X-Accel-Buffering", "no")

	if r.Method != http.MethodPost {
		logRequestError(r, "method_check", newAPIError(errMethodNotAllowed))
		_ = writeSSEEvent(w, "error", errorPayload(newAPIError(errMethodNotAllowed)))
		flusher.Flush()
		return
	}

	req, err := decodePretestRequest(w, r)
	if err != nil {
		logRequestError(r, "decode_pretest_request", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	if err := validateProfile(req.Profile); err != nil {
		logRequestError(r, "validate_profile", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	count, err := normalizeQuestionCount(req.QuestionCount, s.pretest)
	if err != nil {
		logRequestError(r, "normalize_question_count", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	analysisID := uuid.NewString()
	if err := writeSSEEvent(w, "running", runningPayload(msgAnalysisRunning, analysisID)); err != nil {
		return
	}
	flusher.Flush()

	analysis, err := s.service.AnalyzeProfile(r.Context(), req.Profile)
	if err != nil {
		logRequestError(r, "analyze_profile", err)
		_ = writeSSEEvent(w, "failed", failedPayload(analysisID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgAnalysisFinished, analysisID))
	flusher.Flush()

	pretestID := uuid.NewString()
	if err := writeSSEEvent(w, "running", runningPayload(msgPretestRunning, pretestID)); err != nil {
		return
	}
	flusher.Flush()

	pretest, err := s.service.GeneratePretest(r.Context(), req.Profile, analysis, count)
	if err != nil {
		logRequestError(r, "generate_pretest", err)
		_ = writeSSEEvent(w, "failed", failedPayload(pretestID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgPretestFinished, pretestID))
	_ = writeSSEEvent(w, "result", resultPayload(msgPretestFinished, pretest))
	flusher.Flush()
}

func (s *Server) handleKnowledgeQuiz(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		logRequestError(r, "streaming_check", newAPIError(errStreamingMissing))
		writeError(w, http.StatusInternalServerError, newAPIError(errStreamingMissing))
		return
	}

	headers := w.Header()
	headers.Set("Content-Type", "text/event-stream")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("Connection", "keep-alive")
	headers.Set("X-Accel-Buffering", "no")

	if r.Method != http.MethodPost {
		logRequestError(r, "method_check", newAPIError(errMethodNotAllowed))
		_ = writeSSEEvent(w, "error", errorPayload(newAPIError(errMethodNotAllowed)))
		flusher.Flush()
		return
	}

	req, err := decodeKnowledgeQuizRequest(w, r)
	if err != nil {
		logRequestError(r, "decode_knowledge_quiz_request", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	if err := validateProfile(req.Profile); err != nil {
		logRequestError(r, "validate_profile", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	knowledgePoint := strings.TrimSpace(req.KnowledgePoint)
	if knowledgePoint == "" {
		logRequestError(r, "validate_knowledge_point", newAPIError(errKnowledgePoint))
		_ = writeSSEEvent(w, "error", errorPayload(newAPIError(errKnowledgePoint)))
		flusher.Flush()
		return
	}

	count, err := normalizeQuestionCount(req.QuestionCount, s.pretest)
	if err != nil {
		logRequestError(r, "normalize_question_count", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	analysisID := uuid.NewString()
	if err := writeSSEEvent(w, "running", runningPayload(msgAnalysisRunning, analysisID)); err != nil {
		return
	}
	flusher.Flush()

	analysis, err := s.service.AnalyzeProfile(r.Context(), req.Profile)
	if err != nil {
		logRequestError(r, "analyze_profile", err)
		_ = writeSSEEvent(w, "failed", failedPayload(analysisID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgAnalysisFinished, analysisID))
	flusher.Flush()

	quizID := uuid.NewString()
	if err := writeSSEEvent(w, "running", runningPayload(msgKnowledgeQuizRunning, quizID)); err != nil {
		return
	}
	flusher.Flush()

	quiz, err := s.service.GenerateKnowledgeQuiz(r.Context(), req.Profile, analysis, knowledgePoint, count)
	if err != nil {
		logRequestError(r, "generate_knowledge_quiz", err)
		_ = writeSSEEvent(w, "failed", failedPayload(quizID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgKnowledgeQuizFinished, quizID))
	_ = writeSSEEvent(w, "result", resultPayload(msgKnowledgeQuizFinished, quiz))
	flusher.Flush()
}

func (s *Server) handleKnowledgeExplanation(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		logRequestError(r, "streaming_check", newAPIError(errStreamingMissing))
		writeError(w, http.StatusInternalServerError, newAPIError(errStreamingMissing))
		return
	}

	headers := w.Header()
	headers.Set("Content-Type", "text/event-stream")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("Connection", "keep-alive")
	headers.Set("X-Accel-Buffering", "no")

	if r.Method != http.MethodPost {
		logRequestError(r, "method_check", newAPIError(errMethodNotAllowed))
		_ = writeSSEEvent(w, "error", errorPayload(newAPIError(errMethodNotAllowed)))
		flusher.Flush()
		return
	}

	req, err := decodeKnowledgeExplanationRequest(w, r)
	if err != nil {
		logRequestError(r, "decode_knowledge_explanation_request", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	if err := validateProfile(req.Profile); err != nil {
		logRequestError(r, "validate_profile", err)
		_ = writeSSEEvent(w, "error", errorPayload(err))
		flusher.Flush()
		return
	}

	knowledgePoint := strings.TrimSpace(req.KnowledgePoint)
	if knowledgePoint == "" {
		logRequestError(r, "validate_knowledge_point", newAPIError(errKnowledgePoint))
		_ = writeSSEEvent(w, "error", errorPayload(newAPIError(errKnowledgePoint)))
		flusher.Flush()
		return
	}

	analysisID := uuid.NewString()
	if err := writeSSEEvent(w, "running", runningPayload(msgAnalysisRunning, analysisID)); err != nil {
		return
	}
	flusher.Flush()

	analysis, err := s.service.AnalyzeProfile(r.Context(), req.Profile)
	if err != nil {
		logRequestError(r, "analyze_profile", err)
		_ = writeSSEEvent(w, "failed", failedPayload(analysisID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgAnalysisFinished, analysisID))
	flusher.Flush()

	explanationID := uuid.NewString()
	if err := writeSSEEvent(w, "running", runningPayload(msgKnowledgeExplanationRunning, explanationID)); err != nil {
		return
	}
	flusher.Flush()

	markdown, err := s.service.GenerateKnowledgeExplanation(r.Context(), req.Profile, analysis, knowledgePoint)
	if err != nil {
		logRequestError(r, "generate_knowledge_explanation", err)
		_ = writeSSEEvent(w, "failed", failedPayload(explanationID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgKnowledgeExplanationFinished, explanationID))
	flusher.Flush()

	mindMapID := uuid.NewString()
	if err := writeSSEEvent(w, "running", runningPayload(msgKnowledgeMindMapRunning, mindMapID)); err != nil {
		return
	}
	flusher.Flush()

	mindMap, err := s.service.GenerateKnowledgeMindMap(r.Context(), knowledgePoint, markdown)
	if err != nil {
		logRequestError(r, "generate_knowledge_mind_map", err)
		_ = writeSSEEvent(w, "failed", failedPayload(mindMapID, newAPIError(errUpstream)))
		flusher.Flush()
		return
	}

	result := studyplan.KnowledgeExplanation{
		KnowledgePoint: knowledgePoint,
		Markdown:       markdown,
		MindMap:        mindMap,
	}

	_ = writeSSEEvent(w, "finished", finishedPayload(msgKnowledgeMindMapFinished, mindMapID))
	_ = writeSSEEvent(w, "result", resultPayload(msgKnowledgeMindMapFinished, result))
	flusher.Flush()
}

func decodeProfile(w http.ResponseWriter, r *http.Request) (studyplan.Profile, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var profile studyplan.Profile
	if err := decoder.Decode(&profile); err != nil {
		return studyplan.Profile{}, newAPIError(errInvalidJSON)
	}
	if err := decoder.Decode(&struct{}{}); err != nil && !errors.Is(err, io.EOF) {
		return studyplan.Profile{}, newAPIError(errMultipleJSON)
	}

	return profile, nil
}

type pretestRequest struct {
	studyplan.Profile
	QuestionCount *int `json:"question_count"`
}

type knowledgeQuizRequest struct {
	studyplan.Profile
	KnowledgePoint string `json:"knowledge_point"`
	QuestionCount  *int   `json:"question_count"`
}

type knowledgeExplanationRequest struct {
	studyplan.Profile
	KnowledgePoint string `json:"knowledge_point"`
}

func decodePretestRequest(w http.ResponseWriter, r *http.Request) (pretestRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var req pretestRequest
	if err := decoder.Decode(&req); err != nil {
		return pretestRequest{}, newAPIError(errInvalidJSON)
	}
	if err := decoder.Decode(&struct{}{}); err != nil && !errors.Is(err, io.EOF) {
		return pretestRequest{}, newAPIError(errMultipleJSON)
	}

	return req, nil
}

func decodeKnowledgeQuizRequest(w http.ResponseWriter, r *http.Request) (knowledgeQuizRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var req knowledgeQuizRequest
	if err := decoder.Decode(&req); err != nil {
		return knowledgeQuizRequest{}, newAPIError(errInvalidJSON)
	}
	if err := decoder.Decode(&struct{}{}); err != nil && !errors.Is(err, io.EOF) {
		return knowledgeQuizRequest{}, newAPIError(errMultipleJSON)
	}

	return req, nil
}

func decodeKnowledgeExplanationRequest(w http.ResponseWriter, r *http.Request) (knowledgeExplanationRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var req knowledgeExplanationRequest
	if err := decoder.Decode(&req); err != nil {
		return knowledgeExplanationRequest{}, newAPIError(errInvalidJSON)
	}
	if err := decoder.Decode(&struct{}{}); err != nil && !errors.Is(err, io.EOF) {
		return knowledgeExplanationRequest{}, newAPIError(errMultipleJSON)
	}

	return req, nil
}

func validateProfile(profile studyplan.Profile) error {
	if profile.Age != nil && *profile.Age < 0 {
		return newAPIError(errAgeNegative)
	}
	if profile.Language != nil && strings.TrimSpace(*profile.Language) == "" {
		return newAPIError(errLanguageEmpty)
	}
	if profile.Duration != nil && strings.TrimSpace(*profile.Duration) == "" {
		return newAPIError(errDurationEmpty)
	}
	return nil
}

func normalizeQuestionCount(requested *int, limits PretestLimits) (int, error) {
	count := limits.DefaultCount
	if requested != nil {
		if *requested <= 0 {
			return 0, newAPIError(errQuestionCount)
		}
		count = *requested
	}
	if limits.MaxCount > 0 && count > limits.MaxCount {
		count = limits.MaxCount
	}
	if count <= 0 {
		return 0, newAPIError(errQuestionCount)
	}
	return count, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{
		"error": messageForError(err),
	})
}

type ssePayload struct {
	TaskID  string `json:"task_id,omitempty"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func runningPayload(key, taskID string) ssePayload {
	return ssePayload{
		TaskID:  taskID,
		Message: messageForKey(key),
	}
}

func finishedPayload(key, taskID string) ssePayload {
	return ssePayload{
		TaskID:  taskID,
		Message: messageForKey(key),
	}
}

func resultPayload(key string, data any) ssePayload {
	return ssePayload{
		Message: messageForKey(key),
		Data:    data,
	}
}

func errorPayload(err error) ssePayload {
	return ssePayload{
		Message: messageForError(err),
	}
}

func failedPayload(taskID string, err error) ssePayload {
	message := messageForError(err)
	return ssePayload{
		TaskID:  taskID,
		Message: message,
	}
}

func writeSSEEvent(w http.ResponseWriter, event string, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, payload)
	return err
}

func logRequestError(r *http.Request, stage string, err error) {
	if err == nil {
		return
	}
	log.Printf("request failed: method=%s path=%s stage=%s err=%v", r.Method, r.URL.Path, stage, err)
}
