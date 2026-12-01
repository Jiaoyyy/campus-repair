package app

import "testing"

func TestSavedPlaceScope(t *testing.T) {
	places := []savedPlace{{Alias: "我的宿舍", Location: "三号楼402"}, {Alias: "我们楼洗衣房", Location: "三号楼东侧"}}
	for text, want := range map[string]string{
		"我宿舍没电了": "三号楼402", "我宿舍热水器坏了": "三号楼402", "我宿舍空调不制热": "三号楼402", "我宿舍漏水了": "三号楼402", "帮我报修，我的宿舍洗手池下面漏水": "三号楼402", "我们楼洗衣房水管漏水": "三号楼东侧",
		"不是我宿舍漏水了": "", "我宿舍隔壁漏水了": "", "同学说我宿舍漏水了": "", "我宿舍没漏水，是同学宿舍漏水了": "",
		"我宿舍三号楼502漏水了": "", "我宿舍和我们楼洗衣房都漏水了": "",
	} {
		found := reportedPlace(text, places)
		if found == nil && want != "" || found != nil && found.Location != want {
			t.Errorf("unexpected place for %q", text)
		}
	}
	if exactPlaceReply("在我宿舍。", places) == nil || exactPlaceReply("在同学宿舍", places) != nil || exactPlaceReply("宿舍", places) != nil {
		t.Fatal("location clarification matched wrong scope")
	}
	if reportedPlace("我宿舍漏水了", append(places, savedPlace{Alias: "我宿舍"})) != nil {
		t.Fatal("ambiguous alias used")
	}
}

func TestDeclaredDormLocation(t *testing.T) {
	for text, want := range map[string]string{
		"我住梅园3栋406，水管漏水了":   "梅园3栋406",
		"我现在住在梅园 12 栋 402。": "梅园 12 栋 402",
		"同学说我住梅园3栋402":      "", "我之前住梅园3栋402": "", "我宿舍水管漏水了": "",
		"我住梅园3栋406，漏水的是同学宿舍": "",
	} {
		if got := declaredDormLocation(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}
