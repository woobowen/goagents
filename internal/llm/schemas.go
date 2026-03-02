package llm

import (
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/shared"
)

func planSchema() shared.ResponseFormatJSONSchemaJSONSchemaParam {
	return shared.ResponseFormatJSONSchemaJSONSchemaParam{
		Name:        "study_plan",
		Description: openai.String("Structured staged study plan"),
		Schema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"stages"},
			"properties": map[string]any{
				"stages": map[string]any{
					"type":     "array",
					"minItems": 1,
					"items": map[string]any{
						"type":                 "object",
						"additionalProperties": false,
						"required":             []string{"stage_name", "knowledge_points"},
						"properties": map[string]any{
							"stage_name": map[string]any{"type": "string"},
							"knowledge_points": map[string]any{
								"type":     "array",
								"minItems": 1,
								"items":    map[string]any{"type": "string"},
							},
						},
					},
				},
			},
		},
		Strict: openai.Bool(true),
	}
}

func pretestSchema(count int) shared.ResponseFormatJSONSchemaJSONSchemaParam {
	return shared.ResponseFormatJSONSchemaJSONSchemaParam{
		Name:        "pretest_questions",
		Description: openai.String("Structured multiple-choice pretest questions"),
		Schema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"questions"},
			"properties": map[string]any{
				"questions": map[string]any{
					"type":     "array",
					"minItems": 10,
					"maxItems": 40,
					"items": map[string]any{
						"type":                 "object",
						"additionalProperties": false,
						"required":             []string{"stem", "options", "answer", "knowledge_point"},
						"properties": map[string]any{
							"stem": map[string]any{"type": "string"},
							"options": map[string]any{
								"type":     "array",
								"minItems": 1,
								"items":    map[string]any{"type": "string"},
							},
							"answer": map[string]any{"type": "string"},
							"knowledge_point": map[string]any{
								"type": "string",
							},
						},
					},
				},
			},
		},
		Strict: openai.Bool(true),
	}
}

func knowledgeMindMapSchema() shared.ResponseFormatJSONSchemaJSONSchemaParam {
	return shared.ResponseFormatJSONSchemaJSONSchemaParam{
		Name:        "knowledge_mind_map",
		Description: openai.String("Structured mind map for one knowledge point"),
		Schema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"root_topic", "main_branches"},
			"properties": map[string]any{
				"root_topic": map[string]any{"type": "string"},
				"main_branches": map[string]any{
					"type":     "array",
					"minItems": 1,
					"items": map[string]any{
						"type":                 "object",
						"additionalProperties": false,
						"required":             []string{"title", "summary", "sub_topics"},
						"properties": map[string]any{
							"title":   map[string]any{"type": "string"},
							"summary": map[string]any{"type": "string"},
							"sub_topics": map[string]any{
								"type":     "array",
								"minItems": 1,
								"items":    map[string]any{"type": "string"},
							},
						},
					},
				},
			},
		},
		Strict: openai.Bool(true),
	}
}
