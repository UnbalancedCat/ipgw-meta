"""Route PRs using trusted metadata only. Never load files from the PR."""
import json
import os
import subprocess
import sys
import time
from pathlib import Path

REPO = "UnbalancedCat/ipgw-meta"
BASES = {"main", "develop", "website-dev"}


def site_only(files, expected):
    if not expected or len(files) != expected:
        return False
    paths = set()
    for item in files:
        if not item.get("filename") or not item.get("status"):
            return False
        paths.add(item["filename"])
        names = [item["filename"]]
        if item["status"] == "renamed":
            if not item.get("previous_filename"):
                return False
            names.append(item["previous_filename"])
        for name in names:
            if name != "internal/webui/website.txt" and not name.startswith("site/"):
                return False
    return len(paths) == expected


def route(pr, files, approved_sha=""):
    base, head = pr["base"], pr["head"]
    target, source = base["ref"], head["ref"]
    if (base["repo"]["full_name"] != REPO or target not in BASES
            or not head["repo"] or pr["state"] != "open"):
        return False, "Missing or unsupported repository, branch or PR."
    own = head["repo"]["id"] == base["repo"]["id"]
    if own and source == "main" and target in {"develop", "website-dev"}:
        return True, "Sync protected main."
    if target == "develop":
        return True, "Development PR."
    if target == "main":
        if not own:
            return False, "Fork PRs must target develop or website-dev."
        if source == "develop":
            return True, "Release candidate from develop."
        if source.startswith("hotfix/") and approved_sha and head["sha"] == approved_sha:
            return True, "Hotfix approved by the repository owner for this SHA."
        if source != "website-dev":
            return False, "Target develop. Hotfixes require owner approval of the exact SHA."
    if site_only(files, pr["changed_files"]):
        return True, "Website-only changes."
    return False, "Site PRs must only change site/** or internal/webui/website.txt. Use develop."


def api(endpoint, *, payload=None, pages=False):
    args = ["gh", "api", f"repos/{REPO}/{endpoint}"]
    if pages:
        args += ["--paginate", "--slurp"]
    if payload is not None:
        args += ["--method", "POST", "--input", "-"]
    return json.loads(subprocess.check_output(
        args, input=json.dumps(payload).encode() if payload is not None else None))


def matches(head, run):
    # The same commit can appear in several PRs. The number, title and base
    # supplied by an untrusted job are never inputs to the decision.
    return (bool(head.get("repo")) and bool(run.get("head_repository"))
            and head["repo"]["id"] == run["head_repository"]["id"]
            and head["ref"] == run["head_branch"] and head["sha"] == run["head_sha"])


def unique_target(pr, requests):
    return [item["number"] for item in requests
            if item["base"]["ref"] == pr["base"]["ref"]
            and item["head"]["sha"] == pr["head"]["sha"]] == [pr["number"]]


def main():
    env = os.environ
    event = json.loads(Path(env["GITHUB_EVENT_PATH"]).read_text())
    manual = env["GITHUB_EVENT_NAME"] == "workflow_dispatch"
    reviewed = ""
    if manual and env.get("REVIEWED_SHA"):
        owner = REPO.split("/")[0].lower()
        if (env["GITHUB_REF"] != "refs/heads/main"
                or any(env[k].lower() != owner for k in ("GITHUB_ACTOR", "GITHUB_TRIGGERING_ACTOR"))):
            sys.exit("Only the repository owner may authorize a hotfix from main.")
        reviewed = env["REVIEWED_SHA"]

    if manual:
        evaluate(int(env["PR_NUMBER"]), reviewed)
        return
    run = event["workflow_run"]
    if (run["event"] != "pull_request" or run["conclusion"] != "success"
            or run["path"] != ".github/workflows/pr-event.yml"):
        sys.exit("Unexpected metadata event")
    # workflow_run.pull_requests can be empty for forks or contain multiple PRs.
    for page in api("pulls?state=open&per_page=100", pages=True):
        for item in page:
            if matches(item["head"], run) and item["base"]["ref"] in BASES:
                evaluate(item["number"], "", run)


def evaluate(number, reviewed, run=None):
    endpoint = f"pulls/{number}"
    for delay in (0, 2, 4, 8, 12):
        time.sleep(delay)
        pr = api(endpoint)
        if pr["state"] != "open":
            return
        if pr["mergeable"] is not None:
            break
    base, head = pr["base"]["ref"], pr["head"]["sha"]
    if base not in BASES:
        return
    if reviewed:
        if (head != reviewed or base != "main" or not pr["head"]["ref"].startswith("hotfix/")
                or pr["head"]["repo"]["id"] != pr["base"]["repo"]["id"]):
            sys.exit("This is not the reviewed hotfix.")
    elif run and not matches(pr["head"], run):
        return
    if not pr["mergeable"] or not pr["merge_commit_sha"]:
        sys.exit("Resolve conflicts or refresh the merge candidate before retrying.")
    candidate = pr["merge_commit_sha"]
    files = []
    if base == "website-dev" or (base == "main" and pr["head"]["ref"] == "website-dev"):
        files = [f for page in api(endpoint + "/files?per_page=100", pages=True) for f in page]
    allowed, message = route(pr, files, reviewed)
    siblings = [item for page in api(f"pulls?state=open&base={base}&per_page=100", pages=True)
                for item in page]
    if not unique_target(pr, siblings):
        allowed, message = False, "Use a distinct branch tip for each open PR to this target."
    latest = api(endpoint)
    if (latest["state"] != "open" or latest["head"]["sha"] != head
            or latest["base"]["ref"] != base or latest["merge_commit_sha"] != candidate):
        sys.exit("PR changed. Retry for the current candidate.")
    # GitHub rulesets require the PR head. The context isolates each base.
    # Record the exact merge candidate separately for audit and race detection.
    result = api("check-runs", payload={
        "name": f"PR target policy ({base})", "head_sha": head,
        "details_url": f"https://github.com/{REPO}/actions/runs/{os.environ['GITHUB_RUN_ID']}",
        "status": "completed", "conclusion": "success" if allowed else "failure",
        "output": {"title": message, "summary": f"PR #{number} into {base} at {head}, merge candidate {candidate}. {message}"},
    })
    print(result["html_url"], message)
    # The PR check carries the verdict. A rejection is a successful evaluation,
    # and must not short-circuit checks for other PRs from the same branch.


if __name__ == "__main__":
    main()
