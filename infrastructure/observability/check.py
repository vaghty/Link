"""Structural checks only. Container startup and end-to-end signal flow are separate."""
import json
from pathlib import Path

import yaml

root = Path(__file__).resolve().parent
docs = {
    p.relative_to(root).as_posix(): yaml.safe_load(p.read_text())
    for p in root.rglob("*.yml")
}
assert docs["tempo.yml"]["distributor"]["receivers"]["otlp"]["protocols"]["http"]["endpoint"].endswith(":4318")
assert docs["loki.yml"]["limits_config"]["retention_period"] == "24h"
assert docs["prometheus.yml"]["scrape_configs"][0]["dns_sd_configs"][0]["port"] == 8080
sources = {ds["uid"] for ds in docs["grafana/datasources/link.yml"]["datasources"]}
assert len(sources) == 3
dashboards = list((root / "grafana/link").glob("*.json"))
assert len(dashboards) == 3
for path in dashboards:
    board = json.loads(path.read_text())
    assert "synthetic" in board["tags"]
    panels = board["panels"]
    assert len({p["id"] for p in panels}) == len(panels)
    for panel in panels:
        assert panel["datasource"]["uid"] in sources
        assert all(t["expr"] for t in panel["targets"])
print("5 YAML files and 3 dashboard definitions parsed. Datasource references resolve.")
