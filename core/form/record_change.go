package form

import (
	"time"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/iridium/id"
)

type recordChangeMetadata struct {
	recordID   string
	observedAt int64
	instanceID string
}

func resolveRecordChangeMetadata[T core.Model](ctx *ctxForm.FormSubmit[T]) recordChangeMetadata {
	if ctx == nil || ctx.TargetID == "" {
		return recordChangeMetadata{}
	}

	advisory := ctx.State().Advisory()
	observedAt := advisory.ObservedAt
	if observedAt <= 0 {
		observedAt = time.Now().UnixMicro()
	}

	instanceID := id.SanitizeFEID(advisory.InstanceID)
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
