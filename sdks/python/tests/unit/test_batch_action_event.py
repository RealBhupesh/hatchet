from unittest.mock import MagicMock

import pytest

from hatchet_sdk.clients.dispatcher.dispatcher import DispatcherClient
from hatchet_sdk.contracts.dispatcher_pb2 import STEP_EVENT_TYPE_COMPLETED
from hatchet_sdk.runnables.action import BatchEventItem
from hatchet_sdk.runnables.types import BatchMemberId


@pytest.mark.parametrize("action_retry_count", [0, 1])
def test_batch_event_items_leave_retry_count_unset(action_retry_count: int) -> None:
    client = object.__new__(DispatcherClient)
    action = MagicMock(
        worker_id="worker",
        job_id="job",
        action_id="action",
        batch_id="batch",
        retry_count=action_retry_count,
    )

    event = client._build_batch_action_event(
        action,
        STEP_EVENT_TYPE_COMPLETED,
        [
            BatchEventItem(task_run_external_id=BatchMemberId("run-1"), payload="{}"),
            BatchEventItem(task_run_external_id=BatchMemberId("run-2"), payload="{}"),
        ],
    )

    assert [i.task_run_external_id for i in event.items] == ["run-1", "run-2"]
    assert not any(i.HasField("retry_count") for i in event.items)
