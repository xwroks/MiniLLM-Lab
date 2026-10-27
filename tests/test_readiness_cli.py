from __future__ import annotations

import json


def test_ready_cli_emits_structured_nonready_report(tmp_path, capsys):
    from llm_lab.cli import main

    config = tmp_path / "config.yaml"
    config.write_text("training:\n  dataset_size: miniature\n", encoding="utf-8")
    code = main(
        [
            "ready",
            "--stage",
            "pretrain",
            "--config",
            str(config),
            "--project-root",
            str(tmp_path),
            "--format",
            "json",
            "--allow-cpu",
        ]
    )
    payload = json.loads(capsys.readouterr().out)
    assert code == 1
    assert payload["scope"] == "ready.pretrain"
    assert payload["ready"] is False
