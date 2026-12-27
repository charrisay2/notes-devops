package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Note là entity chính của ứng dụng Sổ tay ghi chú.
type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Tags      []string  `json:"tags"`
	Pinned    bool      `json:"pinned"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// NoteInput là dữ liệu client gửi lên khi tạo / sửa ghi chú.
type NoteInput struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
	Pinned  bool     `json:"pinned"`
}

const (
	maxTitleLen   = 200
	maxContentLen = 20000
	maxTags       = 10
	maxTagLen     = 30
)

// Tag hợp lệ: chữ (kể cả tiếng Việt có dấu), số, gạch ngang, gạch dưới.
var tagPattern = regexp.MustCompile(`^[\p{L}\p{N}_-]+$`)

// NormalizeTags làm sạch danh sách tag: bỏ khoảng trắng, bỏ dấu #, chữ thường,
// bỏ trùng, bỏ rỗng. Trả lỗi nếu tag sai định dạng hoặc quá nhiều tag.
func NormalizeTags(raw []string) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, t := range raw {
		t = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t), "#")))
		if t == "" {
			continue
		}
		if utf8.RuneCountInString(t) > maxTagLen {
			return nil, fmt.Errorf("tag %q dài quá %d ký tự", t, maxTagLen)
		}
		if !tagPattern.MatchString(t) {
			return nil, fmt.Errorf("tag %q không hợp lệ: chỉ dùng chữ, số, gạch ngang (-) hoặc gạch dưới (_)", t)
		}
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	if len(out) > maxTags {
		return nil, fmt.Errorf("tối đa %d tag cho mỗi ghi chú", maxTags)
	}
	return out, nil
}

// ValidateNote kiểm tra và chuẩn hoá dữ liệu đầu vào.
func ValidateNote(in NoteInput) (NoteInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Content = strings.TrimSpace(in.Content)

	if in.Title == "" {
		return in, errors.New("tiêu đề không được để trống")
	}
	if utf8.RuneCountInString(in.Title) > maxTitleLen {
		return in, fmt.Errorf("tiêu đề tối đa %d ký tự", maxTitleLen)
	}
	if utf8.RuneCountInString(in.Content) > maxContentLen {
		return in, fmt.Errorf("nội dung tối đa %d ký tự", maxContentLen)
	}

	tags, err := NormalizeTags(in.Tags)
	if err != nil {
		return in, err
	}
	in.Tags = tags
	return in, nil
}

// EscapeLike thoát các ký tự đặc biệt của ILIKE để tìm kiếm theo chuỗi người dùng nhập.
func EscapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// BuildListQuery dựng câu SQL + tham số cho GET /api/notes.
// q: tìm trong title/content, tag: lọc theo tag, pinned: lọc ghim / chưa ghim.
func BuildListQuery(q, tag string, pinned *bool) (string, []any) {
	where := []string{"1=1"}
	args := make([]any, 0, 3)

	if q = strings.TrimSpace(q); q != "" {
		args = append(args, "%"+EscapeLike(q)+"%")
		where = append(where, fmt.Sprintf(`(title ILIKE $%d ESCAPE '\' OR content ILIKE $%d ESCAPE '\')`, len(args), len(args)))
	}
	if tag = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tag), "#"))); tag != "" {
		args = append(args, tag)
		where = append(where, fmt.Sprintf("$%d = ANY(tags)", len(args)))
	}
	if pinned != nil {
		args = append(args, *pinned)
		where = append(where, fmt.Sprintf("pinned = $%d", len(args)))
	}

	sql := `SELECT id, title, content, tags, pinned, created_at, updated_at FROM notes WHERE ` +
		strings.Join(where, " AND ") +
		` ORDER BY pinned DESC, updated_at DESC, id DESC`
	return sql, args
}
