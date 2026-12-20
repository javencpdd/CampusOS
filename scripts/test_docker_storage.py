import importlib.util
import io
import json
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('storage', Path(__file__).with_name('docker-storage.py'))
storage = importlib.util.module_from_spec(spec)
spec.loader.exec_module(storage)


class StorageBoundaries(unittest.TestCase):
    def test_unused_database_is_protected_and_unrelated_volumes_excluded(self):
        volumes = [
            {'Name': 'campusos_postgres-data', 'Mountpoint': '/db', 'Labels': {}},
            {'Name': 'campusos-dev_go-build-cache', 'Mountpoint': '/cache',
             'Labels': {'com.docker.compose.volume': 'go-build-cache'}},
            {'Name': 'other-project-data', 'Mountpoint': '/other', 'Labels': {}},
        ]
        with patch.object(storage, 'docker', side_effect=['', 'volumes', json.dumps(volumes)]), \
                patch('sys.stdout', new_callable=io.StringIO) as output:
            storage.inventory()
        rows = json.loads(output.getvalue())['volumes']
        self.assertEqual(len(rows), 2)
        self.assertEqual(next(r for r in rows if r['host_path'] == '/db')['class'], 'protected-data')

    def test_bind_inventory_includes_workspace_and_backup_without_environment_contents(self):
        containers = [
            {'Name': '/campusos-dev-api-1', 'Config': {'Labels': {'com.docker.compose.project': 'campusos-dev'}, 'Env': ['DATABASE_DSN=secret-value']},
             'Mounts': [{'Type': 'bind', 'Source': '/owned/checkout', 'Destination': '/workspace', 'RW': True}]},
            {'Name': '/campusos-api', 'Config': {}, 'Mounts': [{'Type': 'bind', 'Source': '/owned/private-backups', 'Destination': '/app/backups/database', 'RW': True}]},
            {'Name': '/unrelated', 'Config': {}, 'Mounts': [{'Type': 'bind', 'Source': '/other', 'Destination': '/workspace', 'RW': True}]},
        ]
        with patch.object(storage, 'docker', side_effect=['container-ids', json.dumps(containers), '']), patch('sys.stdout', new_callable=io.StringIO) as output:
            storage.inventory()
        data = json.loads(output.getvalue())
        self.assertEqual(len(data['bind_mounts']), 2)
        backups = [r for r in data['standard_storage_locations'] if r['class'] == 'protected-database-backup']
        self.assertEqual({r['host_path'] for r in backups}, {'/owned/checkout/backups/database/dev', '/owned/private-backups'})
        self.assertNotIn('secret-value', output.getvalue())
        self.assertNotIn('/other', output.getvalue())

    def test_cache_cleanup_rejects_shared_builders_and_shell_input(self):
        for builder in ['default', 'desktop-linux', 'other-project', 'campusos-x;echo private']:
            with self.assertRaises(ValueError):
                storage.cache_command(builder, 10)

    def test_cache_command_only_targets_requested_builder(self):
        command = storage.cache_command('campusos-dev', 10)
        self.assertEqual(command[:3], ['docker', 'buildx', 'prune'])
        self.assertIn('until=10h', command)
        self.assertNotIn('--volumes', command)


if __name__ == '__main__':
    unittest.main()
