"""Fill the release template from the same Markdown shipped with the UI."""
from pathlib import Path
import re
import sys

root = Path(__file__).resolve().parents[1]
source = (root / "internal/webui/version.go").read_text(encoding="utf-8")
notes = (root / "web/src/release-notes.md").read_text(encoding="utf-8").strip()
template = (root / ".github/release-notes/ui-release.md.tmpl").read_text(encoding="utf-8")
tag = sys.argv[1]
version = re.search(r'const historyIntroVersion = "([^"]+)"', source)[1]
core = re.search(r'const DefaultCoreVersion = "([^"]+)"', source)[1]
block = "<!-- changelog-start -->\n__BUNDLED_NOTES__\n<!-- changelog-end -->"
if tag != "ui-v" + version or "`" + core + "`" not in notes or not notes:
    raise SystemExit("UI release tag or bundled protocol version mismatch")
if block not in template or any(
    template.count(marker) != 1 or marker in notes for marker in block.splitlines()
):
    raise SystemExit("Invalid UI release note delimiters")
print(template.replace("__TAG__", tag).replace("__VER__", version)
      .replace("__BUNDLED_NOTES__", notes), end="")
