package task

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	tasktypes "github.com/hatchet-dev/hatchet/internal/services/shared/tasktypes/v1"
)

func TestGroupCancellationsByDispatcher(t *testing.T) {
	dispatcherA, dispatcherB := uuid.New(), uuid.New()
	worker1, worker2, worker3 := uuid.New(), uuid.New(), uuid.New()

	workerIdToDispatcherId := map[uuid.UUID]uuid.UUID{
		worker1: dispatcherA,
		worker2: dispatcherA,
		worker3: dispatcherB,
	}

	onWorker1 := tasktypes.SignalTaskCancelledPayload{TaskId: 1, WorkerId: worker1}
	onWorker2 := tasktypes.SignalTaskCancelledPayload{TaskId: 2, WorkerId: worker2}
	onWorker3 := tasktypes.SignalTaskCancelledPayload{TaskId: 3, WorkerId: worker3}
	neverAssigned := tasktypes.SignalTaskCancelledPayload{TaskId: 4}
	workerWithoutDispatcher := tasktypes.SignalTaskCancelledPayload{TaskId: 5, WorkerId: uuid.New()}

	res := groupCancellationsByDispatcher([]tasktypes.SignalTaskCancelledPayload{
		onWorker1, neverAssigned, onWorker2, workerWithoutDispatcher, onWorker3,
	}, workerIdToDispatcherId)

	assert.Equal(t, map[uuid.UUID][]tasktypes.SignalTaskCancelledPayload{
		dispatcherA: {onWorker1, onWorker2},
		dispatcherB: {onWorker3},
	}, res)
}
