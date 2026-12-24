"""Reproduce the thesis workload in a temporary copy of the pinned simulator."""
import argparse
import json
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
from zipfile import ZipFile

HERE = Path(__file__).resolve().parent


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("repository", type=Path, help="Local LWN-Simulator Git checkout")
    args = parser.parse_args()
    revision = (HERE / "revision.txt").read_text().splitlines()[0].strip()
    with TemporaryDirectory() as tmp:
        root = Path(tmp)
        archive = root / "sources.zip"
        subprocess.run(["git", "archive", "--format=zip", "-o", str(archive),
                        revision, "packages/engine", "packages/contracts"],
                       cwd=args.repository, check=True)
        with ZipFile(archive) as sources:
            sources.extractall(root)
        contracts = root / "packages/contracts"
        (contracts / "generated").mkdir(exist_ok=True)
        subprocess.run(["go", "run", "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0",
                        "-config", "oapi-codegen.yaml", "bundled.yaml"], cwd=contracts, check=True)
        engine = root / "packages/engine"
        target = engine / "internal/runtime/thesis_scalability_test.go"
        overlay = root / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(target): str(HERE / "scalability_test.go")}}))
        subprocess.run(["go", "test", "-overlay", str(overlay), "-count=1", "-v",
                        "./internal/runtime", "-run", "^TestThesisScalability$"],
                       cwd=engine, check=True)


if __name__ == "__main__":
    main()
