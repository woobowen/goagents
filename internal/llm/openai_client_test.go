package llm

import "testing"

func TestDecodeKnowledgeMindMap(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name: "valid json",
			content: `{
				"root_topic": "二分查找",
				"main_branches": [
					{
						"title": "核心思想",
						"summary": "每次把搜索区间缩小一半",
						"sub_topics": ["有序数组", "左右边界"]
					}
				]
			}`,
			wantErr: false,
		},
		{
			name:    "json wrapped in markdown",
			content: "```json\n{\n\t\"root_topic\": \"二分查找\",\n\t\"main_branches\": [{\n\t\t\"title\": \"流程\",\n\t\t\"summary\": \"中点比较后缩小区间\",\n\t\t\"sub_topics\": [\"mid计算\"]\n\t}]\n}\n```",
			wantErr: false,
		},
		{
			name: "missing root topic",
			content: `{
				"root_topic": "",
				"main_branches": [
					{
						"title": "核心思想",
						"summary": "每次把搜索区间缩小一半",
						"sub_topics": ["有序数组"]
					}
				]
			}`,
			wantErr: true,
		},
		{
			name: "missing branch title",
			content: `{
				"root_topic": "二分查找",
				"main_branches": [
					{
						"title": "",
						"summary": "每次把搜索区间缩小一半",
						"sub_topics": ["有序数组"]
					}
				]
			}`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeKnowledgeMindMap(tc.content)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
