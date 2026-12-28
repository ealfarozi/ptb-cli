#!/usr/bin/env python3
"""Write cmd/testdata/api-params.json from the published OpenAPI spec.

usage: scripts/api-params.py <openapi.json>
cmd/parity_test.go checks every data command against it."""
import json, sys

spec = json.load(open(sys.argv[1], encoding="utf-8"))
out = {}
for path, ops in sorted(spec["paths"].items()):
    if "get" not in ops:
        continue
    out[path] = {}
    for p in ops["get"].get("parameters", []):
        if p["in"] != "query":
            continue
        s = p["schema"]
        out[path][p["name"]] = {k: s[k] for k in ("enum", "minimum", "maximum") if k in s}
with open("cmd/testdata/api-params.json", "w", encoding="utf-8") as f:
    json.dump(out, f, indent=1, sort_keys=True)
    f.write("\n")
