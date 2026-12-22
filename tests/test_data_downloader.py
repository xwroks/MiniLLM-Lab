from __future__ import annotations

import json

import pytest

from llm_lab.data import downloader, prepare


def _valid_line(stage: str) -> str:
    if stage == "pretrain":
        return json.dumps({"text": "hello world"}, ensure_ascii=False)
    if stage == "sft":
        return json.dumps(
            {
                "conversations": [
                    {"role": "user", "content": "hi"},
                    {"role": "assistant", "content": "hello"},
                ]
            },
            ensure_ascii=False,
        )
    return json.dumps(
        {
            "chosen": [
                {"role": "user", "content": "q"},
                {"role": "assistant", "content": "good"},
            ],
            "rejected": [
                {"role": "user", "content": "q"},
                {"role": "assistant", "content": "bad"},
            ],
        },
        ensure_ascii=False,
    )


def test_probe_download_sources_sorts_faster_first(monkeypatch):
    def fake_probe(name, base_url, url, *, probe_bytes, timeout):
        speeds = {"ModelScope": 2.0, "Hugging Face": 10.0}
        return downloader.SourceProbe(name, base_url, speeds[name])

    monkeypatch.setattr(downloader, "_probe_one", fake_probe)
    result = downloader.probe_download_sources("pretrain_t2t_mini.jsonl")
    assert [probe.name for probe in result] == ["Hugging Face", "ModelScope"]


def test_download_default_dataset_uses_faster_source_and_local_name(monkeypatch, tmp_path):
    downloader.reset_speed_cache()
    probes = [
        downloader.SourceProbe("Hugging Face", "https://hf.example/dataset", 100.0),
        downloader.SourceProbe("ModelScope", "https://ms.example/dataset", 1.0),
    ]
    monkeypatch.setattr(downloader, "probe_download_sources", lambda remote_file: probes)

    calls: list[tuple[str, str, object]] = []

    def fake_stream(stage, url, temp_path, **kwargs):
        calls.append((stage, url, temp_path))
        temp_path.write_text(_valid_line(stage) + "\n", encoding="utf-8")
        return temp_path.stat().st_size

    monkeypatch.setattr(downloader, "_stream_download", fake_stream)
    target = tmp_path / "pretrain.jsonl"

    result = downloader.download_default_dataset("pretrain", target)

    assert result == target
    assert target.read_text(encoding="utf-8").strip() == _valid_line("pretrain")
    assert calls[0][0] == "pretrain"
    assert calls[0][1] == "https://hf.example/dataset/pretrain_t2t_mini.jsonl"
    assert calls[0][2].name == ".pretrain.jsonl.part"
    assert not calls[0][2].exists()
    downloader.reset_speed_cache()


def test_download_default_dataset_falls_back_when_first_source_invalid(monkeypatch, tmp_path):
    downloader.reset_speed_cache()
    probes = [
        downloader.SourceProbe("ModelScope", "https://ms.example/dataset", 10.0),
        downloader.SourceProbe("Hugging Face", "https://hf.example/dataset", 5.0),
    ]
    monkeypatch.setattr(downloader, "probe_download_sources", lambda remote_file: probes)

    attempted: list[str] = []

    def fake_stream(stage, url, temp_path, **kwargs):
        attempted.append(url)
        if "ms.example" in url:
            temp_path.write_text("<html>error page</html>\n", encoding="utf-8")
        else:
            temp_path.write_text(_valid_line(stage) + "\n", encoding="utf-8")
        return temp_path.stat().st_size

    monkeypatch.setattr(downloader, "_stream_download", fake_stream)
    target = tmp_path / "dpo.jsonl"

    result = downloader.download_default_dataset("dpo", target)

    assert result == target
    assert len(attempted) == 2
    assert "ms.example" in attempted[0]
    assert "hf.example" in attempted[1]
    assert target.read_text(encoding="utf-8").strip() == _valid_line("dpo")
    assert not (tmp_path / ".dpo.jsonl.part").exists()
    downloader.reset_speed_cache()


def test_download_default_dataset_raises_after_both_sources_fail(monkeypatch, tmp_path):
    downloader.reset_speed_cache()
    probes = [
        downloader.SourceProbe("ModelScope", "https://ms.example/dataset", 1.0),
        downloader.SourceProbe("Hugging Face", "https://hf.example/dataset", 1.0),
    ]
    monkeypatch.setattr(downloader, "probe_download_sources", lambda remote_file: probes)

    def fake_stream(stage, url, temp_path, **kwargs):
        temp_path.write_text("{}\n", encoding="utf-8")
        raise OSError(f"network error: {url}")

    monkeypatch.setattr(downloader, "_stream_download", fake_stream)
    target = tmp_path / "sft.jsonl"

    with pytest.raises(downloader.DatasetDownloadError, match="两个站点均失败"):
        downloader.download_default_dataset("sft", target)

    assert not target.exists()
    assert not (tmp_path / ".sft.jsonl.part").exists()
    downloader.reset_speed_cache()


def test_download_default_dataset_keeps_existing_local_file(monkeypatch, tmp_path):
    target = tmp_path / "sft.jsonl"
    target.write_text(_valid_line("sft") + "\n", encoding="utf-8")

    monkeypatch.setattr(
        downloader,
        "probe_download_sources",
        lambda *args, **kwargs: (_ for _ in ()).throw(AssertionError("不应触发测速")),
    )
    monkeypatch.setattr(
        downloader,
        "_stream_download",
        lambda *args, **kwargs: (_ for _ in ()).throw(AssertionError("不应触发下载")),
    )

    result = downloader.download_default_dataset("sft", target)

    assert result == target
    assert target.read_text(encoding="utf-8").strip() == _valid_line("sft")


def test_validate_downloaded_jsonl_rejects_wrong_stage_format(tmp_path):
    path = tmp_path / "bad.jsonl"
    path.write_text(_valid_line("pretrain") + "\n", encoding="utf-8")

    with pytest.raises(ValueError, match="SFT"):
        downloader.validate_downloaded_jsonl("sft", path)


def test_prepare_download_dataset_auto_downloads_default_source(monkeypatch, tmp_path):
    monkeypatch.setattr(prepare, "DATASET_ID", "")
    monkeypatch.setattr(prepare, "RAW_DIR", tmp_path)
    called: dict[str, object] = {}

    def fake_download(stage, target_path):
        called["stage"] = stage
        target_path.write_text(_valid_line(stage) + "\n", encoding="utf-8")
        return target_path

    monkeypatch.setattr(downloader, "download_default_dataset", fake_download)
    target = prepare.download_dataset(
        "sft",
        offline=False,
        dataset_files={"sft": "custom_sft.jsonl"},
        raw_dir=tmp_path,
    )

    assert target == tmp_path / "custom_sft.jsonl"
    assert called == {"stage": "sft"}
    assert target.exists()


def test_prepare_download_dataset_offline_never_calls_downloader(monkeypatch, tmp_path):
    monkeypatch.setattr(
        downloader,
        "download_default_dataset",
        lambda *args, **kwargs: (_ for _ in ()).throw(AssertionError("离线模式不应下载")),
    )
    with pytest.raises(FileNotFoundError):
        prepare.download_dataset("pretrain", offline=True, raw_dir=tmp_path)


def test_train_preflight_auto_prepares_missing_stage(monkeypatch, tmp_path):
    from llm_lab.config import ExperimentConfig
    from llm_lab.training import runner

    monkeypatch.setattr(runner, "PROCESSED_DIR", tmp_path)
    calls: list[dict] = []

    import llm_lab.data.prepare as prepare_module

    monkeypatch.setattr(prepare_module, "prepare_all", lambda **kwargs: calls.append(kwargs))
    config = ExperimentConfig.from_mapping(
        {"data": {"auto_download": False}, "training": {"sft": {"seq_len": 128}}}
    )

    runner.ensure_stage_processed("sft", config)

    assert len(calls) == 1
    assert calls[0]["stages"] == ["sft"]
    assert calls[0]["offline"] is True
    assert calls[0]["seq_lens"] == {"sft": 128}
    assert calls[0]["dataset_files"] == config.data.files
    assert calls[0]["raw_dir"] == config.data.raw_dir

    (tmp_path / "sft_meta.json").write_text("{}", encoding="utf-8")
    calls.clear()
    runner.ensure_stage_processed("sft", config)
    assert calls == []


def test_config_auto_download_default_and_override():
    from llm_lab.config import ExperimentConfig

    assert ExperimentConfig.from_mapping({}).data.auto_download is True
    assert (
        ExperimentConfig.from_mapping({"data": {"auto_download": False}}).data.auto_download
        is False
    )
