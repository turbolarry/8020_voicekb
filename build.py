"""Assemble an offline RPM using a verified voice worker and model."""
from hashlib import sha256
from pathlib import Path
import os
import subprocess as sp
import sys

def run(*args):
    sp.run(args, check=True)

def check(data, digest):
    if sha256(data).hexdigest() != digest:
        raise SystemExit("Wrong component checksum")

if len(sys.argv) != 3:
    raise SystemExit("python3 build.py path/to/upstream.rpm path/to/tiny_acft_q8_0.bin")
source, model = (Path(arg).resolve() for arg in sys.argv[1:])
os.chdir(Path(__file__).resolve().parent)
build = Path("build")
build.mkdir(exist_ok=True)
Path("dist").mkdir(exist_ok=True)
for name in ("keyboard-pre", "keyboard-post", "keyboard-remove", "session", "user-session"):
    run("sh", "-n", name)
check(source.read_bytes(), "35b03775cb1a89b78dd2e7e893c93b91daa2ff6a8c407a03f42d76f93141f1e8")
worker = sp.check_output(["bsdtar", "-xOf", source, "./usr/libexec/futo-keyboard-voice"])
check(worker, "94dad914766bd63b4610877e28e0287bd76b1d6c5c6bd785fbef0f85de979b19")
(build / "futo-keyboard-voice").write_bytes(worker)
voice = model.read_bytes()
check(voice, "07aa4d514144deacf5ffec5cacb36c93dee272fda9e64ac33a801f8cd5cbd953")
(build / "tiny_acft_q8_0.bin").write_bytes(voice)
head, tail = Path("callback_compact.qml.in").read_bytes().split(b"__LOCAL_LEXICON__")
(build / "head").write_bytes(head)
(build / "tail").write_bytes(tail)
run("go", "test", "-count=1", "./...")
sp.run(["go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", "build/dictation-arm64", "."],
       env=dict(os.environ, GOOS="linux", GOARCH="arm64", CGO_ENABLED="0"), check=True)

def cc(*args):
    run("clang", "--target=aarch64-linux-gnu", "-fuse-ld=lld", "-nostdlib", "-fno-builtin", "-O2", *args)

# Cross-link against temporary symbol stubs. The device supplies the real libraries.
for name, symbols in [
    ("libc.so.6", "qsort strcmp printf putchar strlen memcpy exit"),
    ("libsqlite3.so.0", "sqlite3_open_v2 sqlite3_prepare_v2 sqlite3_step sqlite3_finalize sqlite3_close sqlite3_column_text sqlite3_column_int")
]:
    stub = build / (name + ".c")
    stub.write_text("".join("void " + s + "(void){}\n" for s in symbols.split()))
    cc("-shared", "-fPIC", "-Wl,-soname," + name, "-o", build / name, stub)
cc("-fPIE", "-pie", "-Wl,--dynamic-linker=/lib/ld-linux-aarch64.so.1",
   "-Wl,-z,relro,-z,now", "words.c", "build/libc.so.6", "build/libsqlite3.so.0", "-o", "build/word-index")
rpm = Path("dist/callback-compact-1.0.0-1.aarch64.rpm")
run("nfpm", "package", "--packager", "rpm", "--config", "nfpm.yaml", "--target", rpm)
digest = sha256(rpm.read_bytes()).hexdigest()
Path("dist/SHA256SUMS").write_text(digest + "  " + rpm.name + "\n")
print(digest, rpm)
