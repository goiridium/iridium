package form

import (
	"net/url"
	"strconv"
	"time"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/iridium/id"
)

const (
	recordObservedAtField = "_iridium_record_observed_at"
	recordInstanceIDField = "_iridium_record_instance"
)

type recordChangeMetadata struct {
	recordID   string
	observedAt int64
	instanceID string
}

func resolveRecordChangeMetadata[T core.Model](ctx *ctxForm.FormSubmit[T], data url.Values) recordChangeMetadata {
	if ctx == nil || ctx.TargetID == "" {
		return recordChangeMetadata{}
	}

	observedAt, _ := strconv.ParseInt(data.Get(recordObservedAtField), 10, 64)
	if observedAt <= 0 {
		observedAt = time.Now().UnixMicro()
	}

	instanceID := id.SanitizeFEID(data.Get(recordInstanceIDField))
	if instanceID == "" {
		instanceID = id.GetRandCmpID()
	}
	ctx.RecordInstanceIDStr = instanceID

	return recordChangeMetadata{
		recordID:   ctx.TargetID,
		observedAt: observedAt,
		instanceID: instanceID,
	}
}

func withResolvedRecordChangeMetadata(concrete *FormConcrete, metadata recordChangeMetadata) *FormConcrete {
	concrete.WarnOnRecordChangeBool = metadata.recordID != ""
	concrete.RecordIDStr = metadata.recordID
	concrete.RecordObservedAtInt = metadata.observedAt
	concrete.RecordInstanceIDStr = metadata.instanceID
	return concrete
}
