"""Write a flat, deterministic archive of the generated public handbook."""

import gzip
import sys
import tarfile
from pathlib import Path


def pack(source, target):
    with target.open("xb") as file:
        with gzip.GzipFile(filename="", mode="wb", fileobj=file, mtime=0, compresslevel=9) as zipped:
            with tarfile.open(fileobj=zipped, mode="w", format=tarfile.USTAR_FORMAT) as archive:
                for path in sorted(source.iterdir()):
                    if path.is_symlink() or not path.is_file():
                        raise ValueError(f"Unexpected handbook entry: {path.name}")
                    info = tarfile.TarInfo(path.name)
                    info.size = path.stat().st_size
                    info.mode = 0o644
                    with path.open("rb") as content:
                        archive.addfile(info, content)


if __name__ == "__main__":
    pack(Path(sys.argv[1]), Path(sys.argv[2]))
