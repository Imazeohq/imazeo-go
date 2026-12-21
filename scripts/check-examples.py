"""Build every Go program in the public Markdown files without executing it."""
import os
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]
GO = os.environ.get("GO_BINARY", "go")
count = 0
with TemporaryDirectory() as directory:
    folder = Path(directory)
    for doc in sorted([*ROOT.glob("*.md"), *ROOT.glob("openapi/*.md")]):
        source = doc.read_text(encoding="utf-8")
        snippets = re.findall(r"^```go\n(.*?)^```", source, re.MULTILINE | re.DOTALL)
        if doc.parent == ROOT and doc.name in ("README.md", "GUIDE.md") and not snippets:
            raise ValueError(f"No Go examples found in {doc}")
        for index, snippet in enumerate(snippets, 1):
            program = folder / f"{doc.stem}_{index}.go"
            program.write_text(snippet, encoding="utf-8")
            subprocess.run(
                [GO, "build", "-o", str(folder / "sample.exe"), str(program)],
                cwd=ROOT, check=True, env={**os.environ, "GOWORK": "off", "GOPROXY": "off"},
            )
            count += 1
print(f"Compiled {count} Go examples from Markdown.")
