package app

import (
	"testing"
	"unicode/utf8"
)

func TestPassageCitationRoundTrip(t *testing.T) {
	text := "# 照明手册\n🟢报修时请填写楼栋、楼层与房间号。\n灯具冒烟时请远离现场，不要拆卸或接线。\n维修后请核对工单记录。"
	e := Evidence{ID: 7, Generation: 3, Chunk: Chunk{Start: 720, End: 720 + utf8.RuneCountInString(text), Text: text}}
	hit := focusPassage(e, "灯具冒烟后要怎么做")
	if hit.Text != "灯具冒烟时请远离现场，不要拆卸或接线。" {
		t.Fatal(hit)
	}
	ref := candidateRefs([]Evidence{hit})[0]
	restored, ok := ref.passage(e)
	if !ok || restored.Chunk != hit.Chunk {
		t.Fatal(restored)
	}
	if focusPassage(e, "unrelated").Chunk != e.Chunk {
		t.Fatal("lost semantic context")
	}
	ref.Span.End = e.End + 1
	if _, ok = ref.passage(e); ok {
		t.Fatal("accepted invalid bounds")
	}
	ref.Span = nil
	if old, ok := ref.passage(e); !ok || old.Chunk != e.Chunk {
		t.Fatal("legacy citation")
	}
	ref.Generation++
	if _, ok = ref.passage(e); ok {
		t.Fatal("accepted stale generation")
	}
}

func TestEquallyRelevantParagraphsKeepContext(t *testing.T) {
	text := "检查照明开关时先看所在楼层。\n检查照明开关时还需记录房间号。"
	e := Evidence{Chunk: Chunk{Text: text, End: utf8.RuneCountInString(text)}}
	if focusPassage(e, "检查照明开关").Chunk != e.Chunk {
		t.Fatal("tied paragraphs were narrowed")
	}
}

func TestRemoveContainedPassages(t *testing.T) {
	short := Evidence{ID: 1, MaterialID: 7, Generation: 2, Chunk: Chunk{Start: 784, End: 800}}
	full := Evidence{ID: 2, MaterialID: 7, Generation: 2, Chunk: Chunk{Start: 784, End: 871}}
	other := Evidence{ID: 3, MaterialID: 8, Generation: 2, Chunk: short.Chunk}
	hits := removeContainedPassages([]Evidence{short, full, other})
	if len(hits) != 2 || hits[0].ID != full.ID || hits[1].ID != other.ID {
		t.Fatal(hits)
	}
}
