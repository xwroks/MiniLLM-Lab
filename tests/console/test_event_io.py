from __future__ import annotations

from llm_lab.console.workers.event_io import JsonlEventReader, JsonlEventWriter


def test_reader_waits_for_truncated_tail(tmp_path):
    path = tmp_path / "events.jsonl"
    path.write_bytes(b'{"version":1,"sequence":1')

    result = JsonlEventReader(path).read_from(0)

    assert result.events == []
    assert result.next_offset == 0
    assert result.incomplete_tail is True


def test_reader_recovers_when_truncated_tail_is_completed(tmp_path):
    path = tmp_path / "events.jsonl"
    writer = JsonlEventWriter(path, "task-1", 1)
    event = writer.emit("worker.started", "info", {"pid": 42})

    result = JsonlEventReader(path).read_from(0)

    assert result.events == [event]
    assert result.next_offset == path.stat().st_size
    assert result.incomplete_tail is False


def test_writer_assigns_monotonic_sequence(tmp_path):
    writer = JsonlEventWriter(tmp_path / "events.jsonl", "task-1", 1)

    assert writer.emit("worker.started", "info", {}).sequence == 1
    assert writer.emit("worker.completed", "info", {}).sequence == 2


def test_reader_starts_at_supplied_byte_offset(tmp_path):
    path = tmp_path / "events.jsonl"
    writer = JsonlEventWriter(path, "task-1", 1)
    writer.emit("one", "info", {})
    first = JsonlEventReader(path).read_from(0)
    writer.emit("two", "warning", {})

    second = JsonlEventReader(path).read_from(first.next_offset)

    assert [event.event_type for event in second.events] == ["two"]


def test_reader_skips_corrupt_lines_without_wedging(tmp_path):
    path = tmp_path / "events.jsonl"
    writer = JsonlEventWriter(path, "task-1", 1)
    writer.emit("one", "info", {})
    with path.open("ab") as handle:
        handle.write(b'{"broken": \n')
    writer.emit("two", "warning", {})

    result = JsonlEventReader(path).read_from(0)

    assert [event.event_type for event in result.events] == ["one", "two"]
    assert result.skipped == 1
