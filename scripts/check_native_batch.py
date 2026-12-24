"""Check each native installation job in the current Actions run."""
import json
import sys

TARGETS = {"linux-amd64": "full", "linux-arm64": "smoke", "darwin-amd64": "smoke",
           "darwin-arm64": "full", "windows-amd64": "full", "windows-arm64": "smoke"}


def check(jobs):
    expected = {f"Native install ({target}, {mode})" for target, mode in TARGETS.items()}
    expected.add("Package one native-install asset batch")
    passed = {j["name"] for j in jobs if j["conclusion"] == "success"}
    missing = expected - passed
    if missing:
        raise ValueError("Missing successful jobs: " + ", ".join(sorted(missing)))


if __name__ == "__main__":
    check(json.load(sys.stdin)["jobs"])
