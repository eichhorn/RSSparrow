"""Simulate publication events. Test decisions without GitHub or registry writes."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


@unittest.skipUnless(shutil.which('jq') and shutil.which('node'), 'requires jq and node')
class SelectionTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.work = Path(temp.name)
        self.script = Path(__file__).with_name('prepare.sh').resolve()
        (self.work / 'scripts').mkdir()
        shutil.copyfile(self.script.parents[1] / 'channel.cjs', self.work / 'scripts/channel.cjs')
        gh = self.work / 'gh'
        gh.write_text("""#!/bin/sh
set -eu
case "$2" in
  repos/eichhorn/RSSparrow/releases/latest) cat latest.json ;;
  repos/eichhorn/RSSparrow/commits/v0.3.2.2) echo recorded-sha ;;
  *) exit 30 ;;
esac
""")
        gh.chmod(0o700)

    def select(self, event, version='0.3.2.2', sha='recorded-sha', request='', **fields):
        (self.work / 'VERSION').write_text(version + '\n')
        release = dict(tag_name='v0.3.2.2', draft=False, prerelease=False, immutable=True)
        (self.work / 'latest.json').write_text(json.dumps({**release, **fields}))
        temp = Path(tempfile.mkdtemp(dir=self.work))
        out = temp / 'output'
        out.touch()
        env = dict(PATH=str(self.work)+os.pathsep+os.environ['PATH'],
                   GITHUB_EVENT_NAME=event, GITHUB_REPOSITORY='eichhorn/RSSparrow',
                   GITHUB_REF='refs/heads/main', RELEASE_SHA=sha, REQUESTED=request,
                   GITHUB_OUTPUT=str(out), RUNNER_TEMP=str(temp))
        run = subprocess.run(['bash', str(self.script), 'select'], cwd=self.work, env=env,
                             capture_output=True, text=True)
        return run.returncode == 0, out.read_text().strip() == 'publish=yes'

    def test_allowed(self):
        for event in ('workflow_run', 'push', 'workflow_dispatch'):
            self.assertEqual(self.select(event, request='0.3.2.2'), (True, True))

    def test_wrong_version_or_source(self):
        self.assertEqual(self.select('workflow_run', sha='other'), (True, False))
        self.assertEqual(self.select('push', version='0.3.2.3'), (True, False))
        for v in ['0.3.2-beta.1', '0.3.2-dev.1', '0.3.2-demo.1']:
            self.assertEqual(self.select('workflow_run', version=v), (True, False))
        self.assertEqual(self.select('workflow_dispatch', request='0.3.2.1'), (False, False))
        self.assertEqual(self.select('pull_request'), (False, False))
        for key in ['prerelease', 'draft', 'immutable']:
            self.assertEqual(self.select('workflow_run', **{key: key != 'immutable'}), (False, False))
