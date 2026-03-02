package studyplan

// Profile defines the input payload from the caller.
type Profile struct {
	Age         *int    `json:"age"`
	Gender      *string `json:"gender"`
	Language    *string `json:"language"`
	Duration    *string `json:"duration"`
	ProfileText *string `json:"profile_text"`
}

// Stage represents one learning stage in the study plan.
type Stage struct {
	StageName       string   `json:"stage_name"`
	KnowledgePoints []string `json:"knowledge_points"`
}

// Plan is the API response payload.
type Plan struct {
	Stages []Stage `json:"stages"`
}

// PretestQuestion represents a multiple-choice question with an explained answer.
type PretestQuestion struct {
	Stem    string   `json:"stem"`
	Options []string `json:"options"`
	Answer  string   `json:"answer"`
	KnowledgePoint string `json:"knowledge_point"`
}

// Pretest is the API payload for generated pretest questions.
type Pretest struct {
	Questions []PretestQuestion `json:"questions"`
}

// KnowledgeQuiz is the API payload for a knowledge-point focused quiz.
type KnowledgeQuiz struct {
	KnowledgePoint string            `json:"knowledge_point"`
	Questions      []PretestQuestion `json:"questions"`
}

// KnowledgeExplanation is the API payload for a knowledge-point explanation.
type KnowledgeExplanation struct {
	KnowledgePoint string  `json:"knowledge_point"`
	Markdown       string  `json:"markdown"`
	MindMap        MindMap `json:"mind_map"`
}

// MindMap defines a structured mind map extracted from the explanation.
type MindMap struct {
	RootTopic    string          `json:"root_topic"`
	MainBranches []MindMapBranch `json:"main_branches"`
}

// MindMapBranch defines one major branch in the mind map.
type MindMapBranch struct {
	Title     string   `json:"title"`
	Summary   string   `json:"summary"`
	SubTopics []string `json:"sub_topics"`
}

// Defaults defines fallback values for missing profile fields.
type Defaults struct {
	Language     string
	Duration     string
	UnknownValue string
}

// NormalizedProfile is the LLM-facing profile with defaults applied.
type NormalizedProfile struct {
	Age         string `json:"age"`
	Gender      string `json:"gender"`
	Language    string `json:"language"`
	Duration    string `json:"duration"`
	ProfileText string `json:"profile_text,omitempty"`
}
