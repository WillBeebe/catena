"""Check or vendor the shared engineering page assets in independent site checkouts.

Run from Catena: python3 scripts/sync_blueprints.py ../fari/site ../nexum/site
The CSS originates in Nectere's site/*.fari files. After make generate-fari-ui
in Nectere, first run with --styles-from ../nectere/site --write site to refresh
Catena. Add --write to refresh other copies. Use --assets-only for exports
whose public documentation is maintained in a separate repository.
"""

import argparse
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
ASSETS = ('tokens.css', 'blueprint.css', 'shell.css', 'ecosystem.js')


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument('sites', nargs='+', type=Path)
    cli.add_argument('--write', action='store_true')
    cli.add_argument('--styles-from', type=Path, default=ROOT / 'site')
    cli.add_argument('--assets-only', action='store_true')
    args = cli.parse_args()
    stale = []
    for site in args.sites:
        if not (site / 'engineering.html').is_file():
            cli.error(f'Not an engineering site: {site}')
        pairs = [(args.styles_from / name if name.endswith('.css') else ROOT / 'site' / name,
                  site / name) for name in ASSETS]
        if not args.assets_only:
            pairs.append((ROOT / 'scripts' / 'check_public_site.py', site.parent / 'scripts' / 'check_public_site.py'))
        for source, target in pairs:
            if target.is_symlink():
                cli.error(f'Refusing to update symlink: {target}')
            if target.is_file() and target.read_bytes() == source.read_bytes():
                continue
            if args.write:
                if target.suffix == '.css' and target.with_suffix('.fari').exists():
                    cli.error(f'Regenerate {target} with faricss instead of overwriting it')
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_bytes(source.read_bytes())
                print(f'Refreshed {target}')
            else:
                stale.append(str(target))
    if stale:
        raise SystemExit('Out of date: ' + ', '.join(stale))


if __name__ == '__main__':
    main()
