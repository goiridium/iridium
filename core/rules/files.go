package rules

import (
	"fmt"
	"slices"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/files"
)

type RuleValidationCallback func(ctx ctxRules.ICtxRule, files []*files.FileMetadata) (bool, []string)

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

func MinFileSize(sizeBytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []*files.FileMetadata) (bool, []string) {
			for _, f := range files {
				if f.SizeBytes < sizeBytes {
					return false, []string{fmt.Sprintf("File size is less than minimum allowed (%d bytes)", sizeBytes)}
				}
			}
			return true, nil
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
					return false, []string{fmt.Sprintf("File name of %s exceeds maximum allowed length (%d characters)", f.FileNameUnSafe, length)}
				}
			}
			return true, nil
		},
	}
}
