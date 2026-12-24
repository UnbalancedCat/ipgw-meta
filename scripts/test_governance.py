import unittest
from pathlib import Path

from check_native_batch import TARGETS, check
from pr_policy import REPO, matches, route, unique_target
from release_gate import verify

ROOT = Path(__file__).resolve().parents[1]


def pr(target, source, own=False, count=1):
    return {"state": "open", "changed_files": count,
            "base": {"ref": target, "repo": {"id": 1, "full_name": REPO}},
            "head": {"ref": source, "sha": "new", "repo": {"id": 1 if own else 2}}}


class Routing(unittest.TestCase):
    def test_event_identity(self):
        head = pr("develop", "fix/layout")["head"]
        run = {"head_branch": "fix/layout", "head_sha": "new", "head_repository": {"id": 2}}
        self.assertTrue(matches(head, run))
        self.assertFalse(matches(head, dict(run, head_repository={"id": 1})))
        self.assertFalse(matches(head, dict(run, head_repository=None)))
        self.assertFalse(matches(head, dict(run, head_sha="old")))
        self.assertFalse(matches(head, dict(run, head_branch="other")))

    def test_same_head_different_targets(self):
        source = dict(pr("develop", "main", True), number=102)
        other = dict(pr("website-dev", "main", True), number=103)
        self.assertTrue(unique_target(source, [source, other]))
        self.assertFalse(unique_target(source, [source, dict(source, number=104)]))
        self.assertFalse(unique_target(source, []))

    def test_fork(self):
        self.assertTrue(route(pr("develop", "fix/layout"), [])[0])
        for source in ("develop", "website-dev", "hotfix/fast", "fix/layout"):
            self.assertFalse(route(pr("main", source), [{"filename": "site/file"}], "new")[0])

    def test_sync_and_promotion(self):
        for base in ("develop", "website-dev"):
            self.assertTrue(route(pr(base, "main", True), [])[0])
        self.assertTrue(route(pr("main", "develop", True), [])[0])
        self.assertFalse(route(pr("main", "fix/layout", True), [])[0])
        self.assertFalse(route(pr("website-dev", "main"), [{"filename": "web/a", "status": "modified"}])[0])

    def test_website(self):
        site = [{"filename": "site/page.md", "status": "modified"}]
        for request in (pr("website-dev", "fix/site"), pr("main", "website-dev", True)):
            self.assertTrue(route(request, site)[0])
            self.assertFalse(route(request, [{"filename": "site/page.md"}])[0])
            self.assertFalse(route(request, [dict(site[0], filename="web/file")])[0])
            self.assertFalse(route(request, [dict(site[0], status="renamed",
                                                   previous_filename="scripts/a")])[0])
            request["changed_files"] = 2
            self.assertFalse(route(request, site)[0])

    def test_hotfix(self):
        request = pr("main", "hotfix/urgent", True)
        self.assertTrue(route(request, [], "new")[0])
        for approved in ("", "old"):
            self.assertFalse(route(request, [], approved)[0])

    def test_wrong_base_and_missing_source(self):
        self.assertFalse(route(pr("old", "fix/layout"), [])[0])
        request = pr("develop", "fix/layout")
        request["head"]["repo"] = None
        self.assertFalse(route(request, [])[0])


class Publication(unittest.TestCase):
    def setUp(self):
        self.tag = "ui-v1.2.3-beta"
        self.signed = {"tag": self.tag, "object": {"sha": "candidate", "type": "commit"},
                       "verification": {"verified": True}}
        self.status = "ahead"
        self.conclusion = "success"

    def read(self, path):
        if path.startswith("git/ref/"):
            return {"object": {"type": "tag", "sha": "object"}}
        if path == "git/tags/object":
            return self.signed
        if path == "commits/candidate":
            return {"commit": {"verification": {"verified": True}}}
        if path == "compare/candidate...main?per_page=1":
            return {"status": self.status}
        self.assertIn("event=push&branch=main&head_sha=candidate", path)
        return {"workflow_runs": [{"head_sha": "candidate", "conclusion": self.conclusion}]}

    def run_gate(self, kind="ui", event="push", repo=REPO, ref=None, requested=""):
        verify(kind, event, repo, ref or "refs/tags/" + self.tag, "candidate", requested, self.read)

    def test_valid_release(self):
        self.run_gate()
        self.run_gate("docker", "workflow_dispatch", requested=self.tag)
        self.run_gate("docker", "workflow_dispatch", ref="refs/heads/main")
        self.tag = self.signed["tag"] = "v1.2.3"
        self.run_gate("cli")

    def test_wrong_context(self):
        for args in ({"repo": "other/project"}, {"event": "pull_request"}, {"kind": "cli"},
                     {"requested": "ui-v2.0.0"}, {"ref": "refs/heads/main"},
                     {"kind": "docker", "event": "workflow_dispatch", "ref": "refs/heads/develop"}):
            with self.assertRaises(ValueError):
                self.run_gate(**args)

    def test_missing_evidence(self):
        self.conclusion = "failure"
        with self.assertRaises(ValueError):
            self.run_gate()
        self.conclusion = "success"
        self.status = "diverged"
        with self.assertRaises(ValueError):
            self.run_gate()
        self.status = "identical"
        self.signed["verification"]["verified"] = False
        with self.assertRaises(ValueError):
            self.run_gate()

    def test_native_batch(self):
        jobs = [{"name": f"Native install ({k}, {v})", "conclusion": "success"}
                for k, v in TARGETS.items()]
        jobs.append({"name": "Package one native-install asset batch", "conclusion": "success"})
        check(jobs)
        with self.assertRaises(ValueError):
            check(jobs[:-1])
        jobs[0]["conclusion"] = "skipped"
        with self.assertRaises(ValueError):
            check(jobs)

    def test_docker_build_is_read_only(self):
        data = (ROOT / ".github/workflows/release-web-docker.yml").read_text(encoding="utf-8")
        checks, publish = data.split("  publish-image:")
        self.assertNotIn("push: true", checks)
        self.assertNotIn("packages: write", checks)
        self.assertIn("needs.provenance.result == 'success'", publish)
