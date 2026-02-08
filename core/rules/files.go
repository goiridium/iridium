package rules

import (
	"fmt"
	"os"
	"slices"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/types"
)

type RuleValidationCallback func(
	ctx ctxRules.ICtxRule,
	files []*files.FileMetadata,
) (bool, []string)

type FileRule struct {
	ValidationCallback RuleValidationCallback
}

func MaxFileSize(sizeBytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []*files.FileMetadata) (bool, []string) {
			for _, f := range files {
				if f.SizeBytes > sizeBytes {
					return false, []string{fmt.Sprintf("File size exceeds maximum allowed (%d bytes)", sizeBytes)}
				}
			}
			return true, nil
		},
	}

}

func MaxFileCount(count int, targetDir string) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []*files.FileMetadata) (bool, []string) {
			fs, err := os.ReadDir(targetDir)
			if err != nil {
				return false, []string{fmt.Sprintf("Failed to read directory %s: %w", targetDir, err)}
			}
			if len(fs)+len(files) > count {
				return false, []string{fmt.Sprintf("Maximum file count exceeded (%d)", count)}
			}
			return true, []string{}
		},
	}
}

func MaxDirSizeBytes(bytes int64, targetDir string) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []*files.FileMetadata) (bool, []string) {
			fi, err := os.Stat(targetDir)
			if err != nil {
				return false, []string{fmt.Sprintf("Failed to stat directory %s: %w", targetDir, err)}
			}
			if fi.Size() > bytes {
				return false, []string{fmt.Sprintf("Maximum directory size exceeded (%d bytes)", bytes)}
			}
			return true, []string{}
		},
	}
}

func AllowedExtensions(extensions []string) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []*files.FileMetadata) (bool, []string) {
			for _, f := range files {
				if !slices.Contains(extensions, f.ExtensionUnSafe) {
					return false, []string{fmt.Sprintf("File extension of %s not allowed", f.ExtensionUnSafe)}
				}
			}
			return true, nil
		},
	}
}

func AllowedMimeTypes(mimeTypes []string) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []*files.FileMetadata) (bool, []string) {
			for _, f := range files {
				if !slices.Contains(mimeTypes, f.MimeType) {
					return false, []string{fmt.Sprintf("File mime type of %s not allowed", f.MimeType)}
				}
			}
			return true, nil
		},
	}
}

func MaxFileNameLength(length int) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []*files.FileMetadata) (bool, []string) {
			for _, f := range files {
				if len(f.FileNameUnSafe) > length {
					return false, []string{fmt.Sprintf("File name exceeds maximum allowed length (%d characters)", length)}
				}
			}
			return true, nil
		},
	}
}
