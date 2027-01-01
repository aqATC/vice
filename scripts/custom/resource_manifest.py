import hashlib
import json
import pathlib
import shutil
import subprocess

manifest = {}
source_files = pathlib.Path("custom-package/source-resources")
source_files.mkdir(parents=True, exist_ok=True)
names = subprocess.check_output(["git", "ls-files", "-z", "resources/"]).split(b"\0")
for raw in names:
    if not raw:
        continue
    path = pathlib.Path(raw.decode())
    rel = path.relative_to("resources")
    if any(p.startswith(".") for p in rel.parts) or path.name.endswith("~"):
        continue
    if not path.is_file():
        continue
    data = path.read_bytes()
    if data.startswith(b"version https://git-lfs.github.com/spec/v1\n"):
        pointer = dict(line.split(" ", 1) for line in data.decode().splitlines()[1:])
        digest = pointer["oid"].removeprefix("sha256:")
        size = int(pointer["size"])
    else:
        digest = hashlib.sha256(data).hexdigest()
        size = len(data)
        destination = source_files / rel
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(path, destination)
    manifest[rel.as_posix()] = {"hash": digest, "size": size}

models = json.loads(pathlib.Path("resources/models/manifest.json").read_text())
for name, entry in models.items():
    if name != "kokoro-multi-lang-v1_0.zip":
        manifest["models/" + name] = entry

pathlib.Path("util/manifest.json").write_text(json.dumps(manifest, indent=2))
print(f"Generated manifest with {len(manifest)} resource entries")
