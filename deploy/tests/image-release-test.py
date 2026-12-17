#!/usr/bin/env python3
"""通过替身命令验证更新与失败恢复，不连接真实 Docker 或服务器。"""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

SCRIPT = Path(__file__).resolve().parents[1] / 'update-local.sh'


class ImageReleaseTest(unittest.TestCase):
    def run_release(self, scenario):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            deploy = root / 'deploy'
            deploy.mkdir()
            (deploy / '.env').write_text('')
            (deploy / 'docker-compose.local.yml').write_text('original compose')
            # 发布脚本约束远端临时目录的位置，测试使用同样格式。
            with tempfile.TemporaryDirectory(prefix='sub2api-release.', dir='/tmp') as stage:
                staging = Path(stage)
                (staging / 'image.tar.gz').write_text('fake image')
                (staging / 'docker-compose.local.yml').write_text('new compose')
                (staging / 'update-local.sh').write_text(SCRIPT.read_text())
                commands = root / 'bin'
                commands.mkdir()
                docker = commands / 'docker'
                docker.write_text('''#!/usr/bin/env python3
import os, sys
from pathlib import Path
args = sys.argv[1:]
root = Path(os.environ['TEST_ROOT'])
with (root / 'calls').open('a') as log:
    log.write(' '.join(args) + '\\n')
if args[0] == 'inspect':
    template = args[2]
    if 'project' in template: print('deploy')
    elif 'service' in template: print('sub2api')
    elif 'Mounts' in template:
        print('/wrong/data' if os.environ['SCENARIO'] == 'mount' else str(root / 'deploy/data'))
    elif '.Image' in template: print('sha256:running-old-image')
    else:
        marker = root / 'failed'
        if os.environ['SCENARIO'] == 'health' and not marker.exists():
            marker.touch()
            print('unhealthy')
        else: print('healthy')
''')
                docker.chmod(0o755)
                flock = commands / 'flock'
                flock.write_text('#!/bin/sh\nexit 0\n')
                flock.chmod(0o755)
                env = dict(os.environ, PATH=f'{commands}:{os.environ["PATH"]}',
                           TEST_ROOT=str(root.resolve()), SCENARIO=scenario)
                result = subprocess.run(['bash', str(SCRIPT), 'sub2api:test', stage],
                                        cwd=root, env=env, capture_output=True, text=True)
                calls = (root / 'calls').read_text()
                config = (deploy / 'docker-compose.local.yml').read_text()
                return result, calls, config

    def test_success(self):
        result, calls, config = self.run_release('success')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(config, 'new compose')
        self.assertIn('tag sha256:running-old-image sub2api:rollback-', calls)
        self.assertIn('--no-deps --no-build --pull never', calls)
        self.assertNotIn(' build ', calls)

    def test_health_failure_restores(self):
        result, calls, config = self.run_release('health')
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(config, 'original compose')
        self.assertIn('rollback.yml up', calls)
        self.assertIn('旧版本已恢复', result.stderr)

    def test_wrong_mount_stops_before_load(self):
        result, calls, _ = self.run_release('mount')
        self.assertNotEqual(result.returncode, 0)
        self.assertNotIn('load -i', calls)
        self.assertNotIn(' up ', calls)


if __name__ == '__main__':
    unittest.main()
