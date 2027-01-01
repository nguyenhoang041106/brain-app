"""Packs the finished app: python3 pack.py [folder for the ZIP]

The same ZIP goes into installer/payload. Build "Brain app.exe" with build.sh first.
"""
import os
import sys
import zipfile

HERE = os.path.dirname(os.path.abspath(__file__))
NAME = "brain-app-1.0.0"
AWAY = {".git", "installer", "pictures", "dist", "data", "__pycache__", "test-report"}


def files():
    for name in ("Brain app.exe", "README.md", "RESULT.md", "upgrade-rules.json", "LICENSE", "THIRD-PARTY-LICENSES.txt"):
        yield name, name
    yield "docs/Guide.html", "Guide.html"
    for folder, to in (("docs/pictures", "pictures"), ("test-report", "test-report"), ("sample-notes", "examples/sample-notes")):
        for d, _, names in os.walk(os.path.join(HERE, folder)):
            for n in names:
                p = os.path.relpath(os.path.join(d, n), HERE)
                yield p, to + "/" + os.path.relpath(p, folder)
    for d, folders, names in os.walk(HERE):
        folders[:] = sorted(f for f in folders if f not in AWAY)
        for n in names:
            p = os.path.relpath(os.path.join(d, n), HERE)
            if not n.endswith((".exe", ".zip")):
                yield p, "source/" + p


def pack(to):
    path = os.path.join(to, NAME + ".zip")
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as z:
        for source, name in sorted(files(), key=lambda f: f[1]):
            info = zipfile.ZipInfo(f"{NAME}/{name}".replace(os.sep, "/"), (2027, 1, 1, 12, 0, 0))  # the same files always make the same ZIP
            info.compress_type, info.external_attr = zipfile.ZIP_DEFLATED, 0o644 << 16
            with open(os.path.join(HERE, source), "rb") as f:
                z.writestr(info, f.read())
    return path


if __name__ == "__main__":
    for to in [os.path.join(HERE, "installer", "payload")] + sys.argv[1:]:
        print(pack(to))
