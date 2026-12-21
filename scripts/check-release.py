"""Validate the SDK's independent SemVer, version constants and release metadata."""
import hashlib
import json
import os
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MANIFEST = 'version.go'
MANIFEST_PATTERN = 'SDKVersion\\s*=\\s*"([^"]+)"'
version = re.search(MANIFEST_PATTERN, (ROOT / MANIFEST).read_text(), re.MULTILINE).group(1)
assert re.fullmatch(r"(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-[0-9A-Za-z.-]+)?", version), "Invalid SemVer"
package = json.loads((ROOT / "package.json").read_text(encoding="utf-8"))
assert package["version"] == version, "package.json version and SDKVersion disagree"
meta = json.loads((ROOT / "openapi/contract-meta.json").read_text(encoding="utf-8"))
assert meta["sdkVersion"] == version, "Contract and SDKVersion disagree"
snapshot = (ROOT / "openapi/backend.json").read_text(encoding="utf-8")
assert hashlib.sha256(snapshot.encode()).hexdigest() == meta["generatedFromBackend"]["sha256"], "Contract checksum mismatch"
schemas = json.loads(snapshot)["components"]["schemas"]
kinds = (ROOT / "kinds.go").read_text(encoding="utf-8")
for prefix, schema in (("Quote", "CreditQuoteInputDto"), ("Artifact", "ToolArtifactResponseDto")):
    values = re.findall(r'\b' + prefix + r'\w+\s*=\s*"([^"]+)"', kinds)
    expected = schemas[schema]["properties"]["kind"]["enum"]
    assert sorted(values) == sorted(expected), f"Check {prefix} constants"
if os.environ.get("GITHUB_REF_TYPE") == "tag":
    assert os.environ.get("GITHUB_REF_NAME") == "v" + version, "Tag and SDK version disagree"
for required in ("LICENSE", "README.md", "GUIDE.md", "CHANGELOG.md"):
    assert (ROOT / required).is_file(), "Missing package document: " + required
assert "MIT License" in (ROOT / "LICENSE").read_text(), "Review SDK licensing"
mod = (ROOT / "go.mod").read_text()
assert 'module github.com/Imazeohq/imazeo-go' in mod, "go.mod module path must be github.com/Imazeohq/imazeo-go"
print("SDK release metadata valid:", version)
