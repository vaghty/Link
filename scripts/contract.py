"""Compile the HTTP dispatch table and schemas from the same OpenAPI file as the client."""
from pathlib import Path
import json, yaml

spec = yaml.safe_load(Path("docs/contracts/openapi.yaml").read_text())
routes = {}
schemas = spec["components"]["schemas"]
for path, methods in spec["paths"].items():
    for method, op in methods.items():
        key = op["operationId"]
        params = op.get("parameters", [])
        routes[key] = dict(path=path, method=method.upper(), role=op["tags"][0],
                           params=params, body="requestBody" in op)
        for direction, source in (("input",op.get("requestBody")), ("output",op["responses"]["200"])):
            if source:
                schemas[key+"_"+direction] = source["content"]["application/json"]["schema"]
for name, value in {"routes":routes,"schemas":{"components":spec["components"]}}.items():
    Path("apps/api/internal/httpapi/"+name+".json").write_text(json.dumps(value,ensure_ascii=False,sort_keys=True,indent=2)+"\n")
