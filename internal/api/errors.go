package api

import "errors"

const (
	errInvalidJSON      = "invalid_json_body"
	errMultipleJSON     = "invalid_json_multiple"
	errAgeNegative      = "age_negative"
	errLanguageEmpty    = "language_empty"
	errDurationEmpty    = "duration_empty"
	errQuestionCount    = "question_count_invalid"
	errKnowledgePoint   = "knowledge_point_empty"
	errStreamingMissing = "streaming_unsupported"
	errUpstream         = "upstream_error"
	errMethodNotAllowed = "method_not_allowed"
	errInternal         = "internal_error"

	msgAnalysisRunning              = "sse_analysis_running"
	msgAnalysisFinished             = "sse_analysis_finished"
	msgPlanRunning                  = "sse_plan_running"
	msgPlanFinished                 = "sse_plan_finished"
	msgPretestRunning               = "sse_pretest_running"
	msgPretestFinished              = "sse_pretest_finished"
	msgKnowledgeQuizRunning         = "sse_knowledge_quiz_running"
	msgKnowledgeQuizFinished        = "sse_knowledge_quiz_finished"
	msgKnowledgeExplanationRunning  = "sse_knowledge_explanation_running"
	msgKnowledgeExplanationFinished = "sse_knowledge_explanation_finished"
	msgKnowledgeMindMapRunning      = "sse_knowledge_mindmap_running"
	msgKnowledgeMindMapFinished     = "sse_knowledge_mindmap_finished"
)

type apiError struct {
	key string
}

func (e apiError) Error() string {
	return e.key
}

func newAPIError(key string) error {
	return apiError{key: key}
}

func messageForError(err error) string {
	var apiErr apiError
	if errors.As(err, &apiErr) {
		return messageForKey(apiErr.key)
	}
	return messageForKey(errInternal)
}
