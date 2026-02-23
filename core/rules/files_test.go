package rules

import (
	"fmt"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
)

type testFile struct {
	ext  string
	name string
	size int64
	mime string
}

func (f testFile) GetExtension() string { return f.ext }
func (f testFile) GetName() string      { return f.name }
func (f testFile) GetSize() int64       { return f.size }
func (f testFile) GetMimeType() string  { return f.mime }

func runRule(t *testing.T, rule *FileRule, files []FileRuleData) (bool, []string) {
	t.Helper()

	if rule == nil || rule.ValidationCallback == nil {
		t.Fatalf("rule or ValidationCallback is nil")
	}

	var ctx ctxRules.ICtxRule
	ok, msgs := rule.ValidationCallback(ctx, files)
	return ok, msgs
}

func TestMaxFileSize(t *testing.T) {
	t.Run("ok_when_all_files_at_or_below_limit", func(t *testing.T) {
		rule := MaxFileSize(10)
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{size: 0},
			testFile{size: 10},
		})

		if !ok {
			t.Fatalf("expected ok=true, got ok=false with msgs=%v", msgs)
		}
		if msgs != nil {
			t.Fatalf("expected msgs=nil, got %v", msgs)
		}
	})

	t.Run("fails_when_any_file_exceeds_limit", func(t *testing.T) {
		rule := MaxFileSize(10)
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{size: 10},
			testFile{size: 11},
		})

		if ok {
			t.Fatalf("expected ok=false, got ok=true")
		}
		want := []string{fmt.Sprintf("File size exceeds maximum allowed (%d bytes)", int64(10))}
		if len(msgs) != len(want) || msgs[0] != want[0] {
			t.Fatalf("expected msgs=%v, got %v", want, msgs)
		}
	})
}

func TestMaxFileCount(t *testing.T) {
	t.Run("ok_when_at_limit", func(t *testing.T) {
		rule := MaxFileCount(2)
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{}, testFile{},
		})

		if !ok {
			t.Fatalf("expected ok=true, got ok=false with msgs=%v", msgs)
		}
		if msgs == nil || len(msgs) != 0 {
			t.Fatalf("expected empty msgs slice, got %v", msgs)
		}
	})

	t.Run("fails_when_over_limit", func(t *testing.T) {
		rule := MaxFileCount(2)
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{}, testFile{}, testFile{},
		})

		if ok {
			t.Fatalf("expected ok=false, got ok=true")
		}
		want := []string{fmt.Sprintf("Maximum file count exceeded (%d)", 2)}
		if len(msgs) != len(want) || msgs[0] != want[0] {
			t.Fatalf("expected msgs=%v, got %v", want, msgs)
		}
	})
}

func TestMaxDirSizeBytes(t *testing.T) {
	t.Run("ok_when_sum_at_or_below_limit", func(t *testing.T) {
		rule := MaxDirSizeBytes(10)
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{size: 3},
			testFile{size: 7},
		})

		if !ok {
			t.Fatalf("expected ok=true, got ok=false with msgs=%v", msgs)
		}
		if msgs == nil || len(msgs) != 0 {
			t.Fatalf("expected empty msgs slice, got %v", msgs)
		}
	})

	t.Run("fails_when_sum_exceeds_limit", func(t *testing.T) {
		rule := MaxDirSizeBytes(10)
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{size: 10},
			testFile{size: 1},
		})

		if ok {
			t.Fatalf("expected ok=false, got ok=true")
		}
		want := []string{fmt.Sprintf("Maximum directory size exceeded (%d bytes)", int64(10))}
		if len(msgs) != len(want) || msgs[0] != want[0] {
			t.Fatalf("expected msgs=%v, got %v", want, msgs)
		}
	})
}

func TestAllowedExtensions(t *testing.T) {
	t.Run("ok_when_all_extensions_allowed", func(t *testing.T) {
		rule := AllowedExtensions([]string{".jpg", ".png"})
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: ".png"},
		})

		if !ok {
			t.Fatalf("expected ok=true, got ok=false with msgs=%v", msgs)
		}
		if msgs != nil {
			t.Fatalf("expected msgs=nil, got %v", msgs)
		}
	})

	t.Run("extension names normalized", func(t *testing.T) {
		rule := AllowedExtensions([]string{".jpg"})
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: "JPEG"},
			testFile{ext: ".JPEG"},
			testFile{ext: "JPG"},
		})

		if !ok {
			t.Fatalf("expected ok=true, got ok=false with msgs=%v", msgs)
		}
		if msgs != nil {
			t.Fatalf("expected msgs=nil, got %v", msgs)
		}
	})

	t.Run("fails_on_first_disallowed_extension", func(t *testing.T) {
		rule := AllowedExtensions([]string{".jpg"})
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: ".exe"},
			testFile{ext: ".jpg"},
		})

		if ok {
			t.Fatalf("expected ok=false, got ok=true")
		}
		want := []string{fmt.Sprintf("File extension of %s not allowed", ".exe")}
		if len(msgs) != len(want) || msgs[0] != want[0] {
			t.Fatalf("expected msgs=%v, got %v", want, msgs)
		}
	})
}

func TestBlockedExtensions(t *testing.T) {
	t.Run("ok_when_none_blocked", func(t *testing.T) {
		rule := BlockedExtensions([]string{".exe", ".bat"})
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: ".png"},
		})

		if !ok {
			t.Fatalf("expected ok=true, got ok=false with msgs=%v", msgs)
		}
		if msgs != nil {
			t.Fatalf("expected msgs=nil, got %v", msgs)
		}
	})

	t.Run("fails on common extension aliases", func(t *testing.T) {
		rule := AllowedExtensions([]string{".jpg", ".yml", ".html"})
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpeg"},
			testFile{ext: ".yaml"},
			testFile{ext: ".htm"},
		})

		if ok {
			t.Fatalf("expected ok=false, got ok=true with msgs=%v", msgs)
		}
		if msgs == nil {
			t.Fatalf("expected validation message, got nil")
		}
	})

	t.Run("fails_on_first_blocked_extension", func(t *testing.T) {
		rule := BlockedExtensions([]string{".exe", ".bat"})
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: ".exe"},
		})

		if ok {
			t.Fatalf("expected ok=false, got ok=true")
		}
		want := []string{fmt.Sprintf("File extension of %s not allowed", ".exe")}
		if len(msgs) != len(want) || msgs[0] != want[0] {
			t.Fatalf("expected msgs=%v, got %v", want, msgs)
		}
	})
}

func TestAllowedMimeTypes(t *testing.T) {
	t.Run("ok_when_all_mime_types_allowed", func(t *testing.T) {
		rule := AllowedMimeTypes([]string{"image/jpeg", "image/png"})
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{mime: "image/jpeg"},
			testFile{mime: "image/png"},
		})

		if !ok {
			t.Fatalf("expected ok=true, got ok=false with msgs=%v", msgs)
		}
		if msgs != nil {
			t.Fatalf("expected msgs=nil, got %v", msgs)
		}
	})

	t.Run("fails_on_first_disallowed_mime_type", func(t *testing.T) {
		rule := AllowedMimeTypes([]string{"image/jpeg"})
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{mime: "image/jpeg"},
			testFile{mime: "application/octet-stream"},
		})

		if ok {
			t.Fatalf("expected ok=false, got ok=true")
		}
		want := []string{fmt.Sprintf("File mime type of %s not allowed", "application/octet-stream")}
		if len(msgs) != len(want) || msgs[0] != want[0] {
			t.Fatalf("expected msgs=%v, got %v", want, msgs)
		}
	})
}

func TestMaxFileNameLength(t *testing.T) {
	t.Run("ok_when_all_file_names_within_limit", func(t *testing.T) {
		rule := MaxFileNameLength(5)
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{name: "a.txt"},
			testFile{name: "hello"},
		})

		if !ok {
			t.Fatalf("expected ok=true, got ok=false with msgs=%v", msgs)
		}
		if msgs != nil {
			t.Fatalf("expected msgs=nil, got %v", msgs)
		}
	})

	t.Run("fails_when_any_file_name_exceeds_limit", func(t *testing.T) {
		rule := MaxFileNameLength(5)
		ok, msgs := runRule(t, rule, []FileRuleData{
			testFile{name: "toolongname.txt"},
		})

		if ok {
			t.Fatalf("expected ok=false, got ok=true")
		}
		want := []string{fmt.Sprintf("File name exceeds maximum allowed length (%d characters)", 5)}
		if len(msgs) != len(want) || msgs[0] != want[0] {
			t.Fatalf("expected msgs=%v, got %v", want, msgs)
		}
	})
}
