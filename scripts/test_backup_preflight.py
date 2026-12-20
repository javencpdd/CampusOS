import os
from pathlib import Path
import subprocess
import tempfile
import unittest

SCRIPT = Path(__file__).resolve().parents[1] / 'deploy/docker/backup-preflight.sh'


class BackupPreflight(unittest.TestCase):
    def run_preflight(self, client):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / 'bin').mkdir()
            protocol = root / 'bin/campusosctl'
            protocol.write_text(r"""#!/usr/bin/env bash
case "$1:$2" in
  database:protocol) echo campusos.database-environment/v1 ;;
  database:environment)
    [[ $3 == --file && $5 == --client && $6 == pg_dump && $7 == --host-only ]] || exit 2
    printf '%s\0%s\0' CAMPUSOS_PG_CLIENT_DSN 'dbname=owned-preflight' >"$4" ;;
  storage:layout) ;;
  *) exit 2 ;;
esac
""")
            protocol.chmod(0o755)
            for name, body in [
                ('pg_dump', f'echo "pg_dump (PostgreSQL) {client}"'),
                ('psql', '[[ "$2" == --dbname && "$3" == dbname=owned-preflight ]] && echo 160014'),
            ]:
                path = root / 'bin' / name
                path.write_text(f'#!/usr/bin/env bash\n{body}\n')
                path.chmod(0o755)
            env = dict(os.environ, PATH=str(root / 'bin') + os.pathsep + os.environ['PATH'])
            return subprocess.run(['bash', str(SCRIPT)], cwd=root, env=env, capture_output=True, text=True)

    def test_mismatch_refused_before_maintenance(self):
        result = self.run_preflight('15.20')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('does not match PostgreSQL major 16', result.stderr)

    def test_matching_major_is_accepted(self):
        result = self.run_preflight('16.16')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn('major 16', result.stdout)


if __name__ == '__main__':
    unittest.main()
