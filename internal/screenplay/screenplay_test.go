package screenplay

import (
	"strings"
	"testing"
)

func TestReadFormRequiresTitle(t *testing.T) {
	if _, err := readForm(map[string]interface{}{"title": "  "}); err == nil {
		t.Fatal("expected error for empty title")
	}
}

func TestReadFormRejectsUnknownStatus(t *testing.T) {
	if _, err := readForm(map[string]interface{}{"title": "剧本", "status": "随便"}); err == nil {
		t.Fatal("expected error for unknown status")
	}
}

func TestReadFormLimitsAndCounts(t *testing.T) {
	form, err := readForm(map[string]interface{}{
		"title":       " 夜航 ",
		"status":      "初稿",
		"content":     "内景 咖啡馆 - 日\n\n张三：你好。",
		"word_count":  float64(12),
		"scene_count": float64(-3),
	})
	if err != nil {
		t.Fatal(err)
	}
	if form.Title != "夜航" || form.WordCount != 12 || form.SceneCount != 0 {
		t.Fatalf("unexpected form: %+v", form)
	}

	if _, err := readForm(map[string]interface{}{"title": strings.Repeat("长", 201)}); err == nil {
		t.Fatal("expected error for too long title")
	}
}
