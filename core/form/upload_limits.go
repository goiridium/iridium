package form

import (
	"math"
	"strconv"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/logger"
)

// warnOfUploadLimits says, in development, which upload fields were given a
// size limit above what a request of the app can carry. The uploader names the
// smaller limit, so the field works, but not as its developer wrote it.
func warnOfUploadLimits(nodes []*field.FieldNode, cfg *config.IridiumConfig, route string) {
	if !cfg.IsDevelopment() {
		return
	}
	for _, node := range nodes {
		limit, request := node.UploadLimit(), cfg.MaxMultiPartFormSizeBytes
		if carried := fields.UploadLimit(limit, request); carried < limit {
			logger.Warn("The upload field %q of the form %s has a MaxSizeBytes of %s, but takes files up to %s: a request, the rest of the form included, is held to %s. Raise MaxMultiPartFormSizeBytes in the config to take larger files.",
				node.Name, route, megabytes(limit), megabytes(carried), megabytes(request))
		}
		warnOfUploadLimits(node.Children(), cfg, route)
	}
}

// megabytes writes a size for the log, in megabytes of 1024 * 1024 bytes.
func megabytes(bytes int64) string {
	return strconv.FormatFloat(math.Round(float64(bytes)/(1<<20)*100)/100, 'f', -1, 64) + " MB"
}
