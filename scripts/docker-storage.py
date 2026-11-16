#!/usr/bin/env python3
"""Read-only volume inventory; cache pruning is restricted to a project builder."""
import argparse
import json
import subprocess
from pathlib import PurePosixPath


def docker(*args):
    return subprocess.check_output(['docker', *args], text=True)


def inventory():
    containers = docker('ps', '-aq').split()
    owners = {}
    binds = []
    locations = []
    if containers:
        for item in json.loads(docker('inspect', *containers)):
            container = item['Name'].lstrip('/')
            labels = item.get('Config', {}).get('Labels') or {}
            campusos = container.startswith('campusos') or labels.get('com.docker.compose.project', '').startswith('campusos')
            for mount in item.get('Mounts', []):
                if mount['Type'] == 'volume':
                    owners.setdefault(mount['Name'], []).append(item['Name'].lstrip('/'))
                elif campusos and mount['Type'] == 'bind':
                    destination = mount['Destination']
                    source = mount['Source']
                    binds.append({'container': container, 'host_path': source,
                                  'container_path': destination, 'read_only': not mount.get('RW', True)})
                    if destination == '/workspace':
                        for relative, kind in [('data', 'protected-application-data'),
                                               ('backups/database/dev', 'protected-database-backup')]:
                            locations.append({'container': container,
                                              'host_path': str(PurePosixPath(source.replace('\\', '/')) / relative),
                                              'container_path': destination + '/' + relative,
                                              'class': kind, 'evidence': 'standard-development-workspace-bind'})
                    elif destination == '/app/backups/database':
                        locations.append({'container': container, 'host_path': source,
                                          'container_path': destination, 'class': 'protected-database-backup',
                                          'evidence': 'dedicated-backup-bind'})
    names = docker('volume', 'ls', '-q').split()
    rows = []
    for item in json.loads(docker('volume', 'inspect', *names)) if names else []:
        labels = item.get('Labels') or {}
        name = item['Name']
        if not (name.startswith('campusos') or labels.get('com.docker.compose.project', '').startswith('campusos')):
            continue
        kind = labels.get('com.docker.compose.volume', name)
        cache = kind in {'go-build-cache', 'go-module-cache', 'web-node-modules',
                         'admin-node-modules', 'docs-node-modules', 'plugin-ui-node-modules'}
        rows.append({'volume': name, 'class': 'rebuildable-cache' if cache else 'protected-data',
                     'containers': owners.get(name, []), 'host_path': item['Mountpoint']})
    print(json.dumps({'volumes': sorted(rows, key=lambda r: r['volume']),
                      'bind_mounts': sorted(binds, key=lambda r: (r['container'], r['container_path'])),
                      'standard_storage_locations': sorted(locations, key=lambda r: (r['container'], r['container_path'])),
                      'project_files': 'development: workspace/data and host backups; deployment: campusos-data volume and dedicated backup bind. Custom effective roots: campusosctl storage layout.',
                      'note': 'No container reference does not mean disposable. No volume deletion is implemented.'},
                     ensure_ascii=False, indent=2))


def cache_command(builder, hours):
    # The engine/default builder is shared with unrelated projects.
    if not builder.startswith('campusos-') or not all(c.isalnum() or c in '-_' for c in builder):
        raise ValueError('Use a dedicated campusos-* builder; shared/default builder is excluded')
    if not 1 <= hours <= 8760:
        raise ValueError('keep-hours must be between 1 and 8760')
    return ['docker', 'buildx', 'prune', '--builder', builder, '--filter', f'until={hours}h', '--force']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest='command', required=True)
    commands.add_parser('inventory')
    prune = commands.add_parser('cache-prune')
    prune.add_argument('--builder', required=True)
    prune.add_argument('--keep-hours', type=int, default=10)
    prune.add_argument('--apply', action='store_true')
    args = parser.parse_args()
    if args.command == 'inventory':
        inventory()
        return
    try:
        command = cache_command(args.builder, args.keep_hours)
    except ValueError as error:
        parser.error(str(error))
    print(json.dumps({'command': command, 'apply': args.apply}))
    if args.apply:
        subprocess.run(command, check=True)


if __name__ == '__main__':
    main()
