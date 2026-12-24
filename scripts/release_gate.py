"""Verify release provenance using GitHub's signed tag and main push records."""
import json
import os
import re
import subprocess
import sys

REPO = "UnbalancedCat/ipgw-meta"


def get(path):
    return json.loads(subprocess.check_output(["gh", "api", f"repos/{REPO}/{path}"]))


def require(condition, message):
    if not condition:
        raise ValueError(message)


def verify(kind, event, repo, ref, sha, requested="", read=get):
    require(repo == REPO and kind in {"cli", "ui", "docker"}, "Unexpected source")
    require(event == "push" or (event == "workflow_dispatch" and kind != "cli"),
            "Unexpected publishing event")
    if event == "workflow_dispatch" and ref == "refs/heads/main":
        require(kind == "docker" and not requested, "Select the existing signed tag as ref")
    else:
        prefix = "v" if kind == "cli" else "ui-v"
        tag = ref.removeprefix("refs/tags/")
        require(ref.startswith("refs/tags/") and re.fullmatch(
            prefix + r"[0-9]+\.[0-9]+\.[0-9]+(?:[.-][0-9A-Za-z.-]+)?", tag),
            "Unexpected release ref")
        require(not requested or requested == tag, "Input tag does not match the selected ref")
        obj = read(f"git/ref/tags/{tag}")["object"]
        require(obj["type"] == "tag", "Use a signed annotated tag")
        signed = read("git/tags/" + obj["sha"])
        require(signed["verification"]["verified"] and signed["tag"] == tag
                and signed["object"]["type"] == "commit" and signed["object"]["sha"] == sha,
                "Tag signature or commit mismatch")
    require(read(f"commits/{sha}")["commit"]["verification"]["verified"],
            "Commit must have a verified signature")
    comparison = read(f"compare/{sha}...main?per_page=1")
    require(comparison["status"] in {"identical", "ahead"}, "Commit is outside main")
    for workflow in ("ci.yml", "native-install.yml"):
        runs = read(f"actions/workflows/{workflow}/runs?event=push&branch=main&head_sha={sha}&per_page=1")
        require(runs["workflow_runs"], f"Missing main push for {workflow}")
        run = runs["workflow_runs"][0]
        require(run["head_sha"] == sha and run["conclusion"] == "success",
                f"Wait for a successful main push for {workflow}")


if __name__ == "__main__":
    verify(sys.argv[1], os.environ["RELEASE_EVENT"], os.environ["GITHUB_REPOSITORY"],
           os.environ["GITHUB_REF"], os.environ["GITHUB_SHA"], os.getenv("REQUESTED_TAG", ""))
