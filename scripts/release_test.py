"""Offline release policy tests. No release, tag or GitHub request is made."""
import hashlib
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import release


class PolicyTests(unittest.TestCase):
    def test_internal_files_cannot_publish(self):
        with tempfile.TemporaryDirectory() as work:
            folder = Path(work)
            (folder / "internal-linux-amd64.tar.gz").write_bytes(b"fixture")
            with self.assertRaisesRegex(ValueError, "20 base packages"):
                release.verify(folder, "a" * 40, folder / "untrusted", "0" * 64)

    def test_signature_input(self):
        with tempfile.TemporaryDirectory() as work:
            folder = Path(work)
            ring = folder / "keyring"
            ring.write_bytes(b"invalid test key")
            with self.assertRaisesRegex(ValueError, "Untrusted signing keyring"):
                release.verify_sums(folder, {}, ring, "0" * 64)
            (folder / "SHA256SUMS").write_bytes(b"unexpected")
            with self.assertRaisesRegex(ValueError, "file list"):
                release.verify_sums(folder, {}, ring, release.digest(ring))

    def test_no_local_publish(self):
        with patch.dict(os.environ, {}, clear=True), patch.object(release, "api") as api:
            with self.assertRaisesRegex(ValueError, "Protected main"):
                release.publish(Path("."), "a" * 40, {}, "")
            api.assert_not_called()

    def test_asset_integrity(self):
        sha = hashlib.sha256(b"test").hexdigest()
        asset = dict(state="uploaded", name="LICENSE", digest="sha256:" + sha)
        release.match_assets({"assets": [asset]}, {"LICENSE": sha})
        for assets in ([], [asset, asset], [dict(asset, digest="other")], [dict(asset, state="open")]):
            with self.assertRaises(ValueError):
                release.match_assets({"assets": assets}, {"LICENSE": sha})

    def test_publication_conflicts_and_cleanup(self):
        # Exercise only the state transitions with an in-memory API double.
        sha = "a" * 40
        env = dict(GITHUB_ACTIONS="true", GITHUB_REPOSITORY=release.REPO, GITHUB_REF="refs/heads/main",
                   GITHUB_REF_PROTECTED="true", GITHUB_SHA=sha)
        main = dict(protected=True, commit={"sha": sha})
        with patch.dict(os.environ, env), patch.object(release, "api") as api:
            api.side_effect = [[], main, [{"ref": "refs/tags/v1.0.0"}]]
            with self.assertRaisesRegex(ValueError, "Existing tag"):
                release.publish(Path("."), sha, {}, "")
            self.assertTrue(all(call.args[0] == "GET" for call in api.call_args_list))
            for draft in (True, False):
                api.reset_mock()
                api.side_effect = [[], main, [], {"id": 13}, ValueError("upload failed"),
                                   {"draft": draft}, None]
                with self.assertRaisesRegex(ValueError, "upload failed"):
                    release.publish(Path("."), sha, {"LICENSE": "test"}, "")
                deleted = [call.args[1] for call in api.call_args_list if call.args[0] == "DELETE"]
                self.assertEqual(deleted, ["releases/13"] if draft else [])


if __name__ == "__main__":
    unittest.main()
