package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeTags(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"rỗng", nil, []string{}},
		{"bỏ khoảng trắng, dấu #, chữ thường, bỏ trùng", []string{"  Go ", "#DevOps", "go", "DEV", "", "   "}, []string{"go", "devops", "dev", "fix"}},
		{"giữ tiếng Việt có dấu", []string{"Học-Tập", "Lập_trình", "HỌC-TẬP"}, []string{"học-tập", "lập_trình"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeTags(tc.in)
			if err != nil {
				t.Fatalf("không ngờ lỗi: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("NormalizeTags(%v) = %v, muốn %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestNormalizeTagsErrors(t *testing.T) {
	if _, err := NormalizeTags([]string{"có khoảng trắng"}); err == nil {
		t.Fatal("muốn lỗi với tag chứa khoảng trắng")
	}
	if _, err := NormalizeTags([]string{"ok", "tag@xấu"}); err == nil {
		t.Fatal("muốn lỗi với ký tự đặc biệt")
	}
	long := strings.Repeat("a", maxTagLen+1)
	if _, err := NormalizeTags([]string{long}); err == nil {
		t.Fatal("muốn lỗi với tag quá dài")
	}
	many := make([]string, 0, maxTags+1)
	for i := 0; i <= maxTags; i++ {
		many = append(many, "tag"+string(rune('a'+i)))
	}
	if _, err := NormalizeTags(many); err == nil {
		t.Fatalf("muốn lỗi khi có hơn %d tag", maxTags)
	}
}

func TestValidateNote(t *testing.T) {
	ok, err := ValidateNote(NoteInput{Title: "  Mua sữa  ", Content: "  2 hộp  ", Tags: []string{"#Việc", "việc"}, Pinned: true})
	if err != nil {
		t.Fatalf("không ngờ lỗi: %v", err)
	}
	if ok.Title != "Mua sữa" || ok.Content != "2 hộp" {
		t.Fatalf("chưa trim đúng: %+v", ok)
	}
	if !reflect.DeepEqual(ok.Tags, []string{"việc"}) {
		t.Fatalf("tags = %v, muốn [việc]", ok.Tags)
	}
	if !ok.Pinned {
		t.Fatal("mất cờ pinned")
	}

	bad := []NoteInput{
		{Title: "   "},
		{Title: strings.Repeat("x", maxTitleLen+1)},
		{Title: "ok", Content: strings.Repeat("y", maxContentLen+1)},
		{Title: "ok", Tags: []string{"sai tag"}},
	}
	for i, in := range bad {
		if _, err := ValidateNote(in); err == nil {
			t.Fatalf("trường hợp xấu #%d không trả lỗi: %+v", i, in)
		}
	}
}

func TestEscapeLike(t *testing.T) {
	got := EscapeLike(`100%_done\now`)
	want := `100\%\_done\\now`
	if got != want {
		t.Fatalf("EscapeLike = %q, muốn %q", got, want)
	}
}

func TestBuildListQuery(t *testing.T) {
	// Không lọc gì
	sql, args := BuildListQuery("", "", nil)
	if len(args) != 0 {
		t.Fatalf("muốn 0 args, có %v", args)
	}
	if !strings.Contains(sql, "ORDER BY pinned DESC, updated_at DESC, id DESC") {
		t.Fatalf("thiếu ORDER BY: %s", sql)
	}

	// Tìm kiếm + lọc tag + lọc pinned
	pinned := true
	sql, args = BuildListQuery(" 100% ", "#DevOps", &pinned)
	if len(args) != 3 {
		t.Fatalf("muốn 3 args, có %v", args)
	}
	if args[0] != `%100\%%` {
		t.Fatalf("arg0 = %v, muốn %%100\\%%%%", args[0])
	}
	if args[1] != "devops" {
		t.Fatalf("arg1 = %v, muốn devops", args[1])
	}
	if args[2] != true {
		t.Fatalf("arg2 = %v, muốn true", args[2])
	}
	for _, frag := range []string{"title ILIKE $1", "content ILIKE $1", "$2 = ANY(tags)", "pinned = $3"} {
		if !strings.Contains(sql, frag) {
			t.Fatalf("SQL thiếu %q: %s", frag, sql)
		}
	}

	// Chỉ lọc chưa ghim
	f := false
	sql, args = BuildListQuery("", "", &f)
	if len(args) != 1 || args[0] != false || !strings.Contains(sql, "pinned = $1") {
		t.Fatalf("lọc pinned=false sai: args=%v sql=%s", args, sql)
	}
}
