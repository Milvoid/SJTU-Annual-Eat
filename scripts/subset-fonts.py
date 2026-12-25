"""Rebuild the bundled WOFF2 files from pinned, checksum-verified OFL sources."""
import hashlib
import json
import re
import subprocess
import tempfile
from pathlib import Path
from urllib.parse import quote
from urllib.request import urlopen

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / "assets/fonts"
CACHE = ROOT / "build/font-sources"
REVISION = "ea38d571f5afd617cab890d5e86377c75ced3e99"
DIGITS = "0123456789.:¥, "


def title_text(obj, keys=()):
    if isinstance(obj, dict):
        return "".join(title_text(value, (*keys, key)) for key, value in obj.items())
    if keys[-1] in ("title", "eyebrow", "label") or "labels" in keys:
        return re.sub(r"{[^}]*}", "", obj)
    return ""


def subset(name, upstream, checksum, characters, axes=None):
    source = CACHE / (name + ".ttf")
    if not source.exists() or hashlib.sha256(source.read_bytes()).hexdigest() != checksum:
        url = f"https://raw.githubusercontent.com/google/fonts/{REVISION}/ofl/{name}/{quote(upstream)}"
        with urlopen(url, timeout=90) as response:
            data = response.read()
        if hashlib.sha256(data).hexdigest() != checksum:
            raise ValueError(f"Unexpected source font: {name}")
        CACHE.mkdir(parents=True, exist_ok=True)
        source.write_bytes(data)
    with tempfile.TemporaryDirectory() as work:
        result = Path(work) / "subset.woff2"
        subprocess.run(["pyftsubset", source, "--text=" + characters,
                        "--flavor=woff2", "--layout-features=*", "--output-file=" + str(result)], check=True)
        if axes:
            subprocess.run(["fonttools", "varLib.instancer", result, *axes, "--no-recalc-timestamp",
                            "--output", result], check=True)
        target = OUTPUT / (name + ".woff2")
        data = result.read_bytes()
        if not target.exists() or target.read_bytes() != data:
            target.write_bytes(data)


if __name__ == "__main__":
    templates = ROOT / "templates"
    text = title_text(json.loads((templates / "copy.json").read_text()))
    for page in templates.glob("*.html"):
        for heading in re.findall(r"<h[1-3]\b[^>]*>(.*?)</h[1-3]>", page.read_text(), re.S):
            text += re.sub(r"{{.*?}}|<[^>]+>", "", heading)
    characters = "".join(sorted(set(text + DIGITS + "，。！？：、·—（）「」")))
    subset("notosanssc", "NotoSansSC[wght].ttf", "a3041811a78c361b1de50f953c805e0244951c21c5bd412f7232ef0d899af0da", characters, ["wght=600"])
    subset("fraunces", "Fraunces[SOFT,WONK,opsz,wght].ttf", "177ff6c0f14e5550a3c624247cd1189611d4eb65d000b14944c63d967958abbb", DIGITS)
    subset("inter", "Inter[opsz,wght].ttf", "29160a80ff49ddcab2c97711247e08b1fab27a484a329ce8b813d820dc559031", DIGITS, ["opsz=32", "wght=600"])
