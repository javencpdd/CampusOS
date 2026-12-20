import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class BoundedLogs(unittest.TestCase):
    def test_retention_keeps_stdout_and_bounds_files(self):
        with tempfile.TemporaryDirectory() as tmp:
            log = Path(tmp) / 'api.log'
            payload = ''.join(f'{i}:用途与路径 $() `literal`\n' for i in range(50))
            env = dict(os.environ, CAMPUSOS_LOG_MAX_BYTES='80', CAMPUSOS_LOG_KEEP='3')
            result = subprocess.run(['bash', str(ROOT / 'deploy/docker/bounded-log.sh'), str(log)],
                                    input=payload.encode(), env=env, capture_output=True, check=True)
            self.assertEqual(result.stdout, payload.encode())
            files = list(Path(tmp).iterdir())
            self.assertLessEqual(len(files), 4)
            self.assertTrue(all(p.stat().st_size <= 80 for p in files))
            self.assertIn('49:', log.read_text())

    def test_large_record_and_existing_history(self):
        with tempfile.TemporaryDirectory() as tmp:
            log = Path(tmp) / 'api.log'
            log.write_text('historical log')
            env = dict(os.environ, CAMPUSOS_LOG_MAX_BYTES='16', CAMPUSOS_LOG_KEEP='2')
            subprocess.run(['bash', str(ROOT / 'deploy/docker/bounded-log.sh'), str(log)],
                           input=b'x' * 100 + b'\n', env=env, capture_output=True, check=True)
            self.assertEqual(log.stat().st_size, 16)
            self.assertEqual(Path(str(log) + '.1').read_text(), 'historical log')

    def test_rejects_symlink(self):
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp) / 'private'
            target.write_text('retained')
            log = Path(tmp) / 'api.log'
            log.symlink_to(target)
            result = subprocess.run(['bash', str(ROOT / 'deploy/docker/bounded-log.sh'), str(log)],
                                    input=b'new\n', capture_output=True)
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(target.read_text(), 'retained')


if __name__ == '__main__':
    unittest.main()
