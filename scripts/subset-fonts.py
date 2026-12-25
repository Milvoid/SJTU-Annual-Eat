"""Rebuild the bundled WOFF2 files from pinned, checksum-verified OFL sources."""
import hashlib
import json
import re
import subprocess
import tempfile
from pathlib import Path
from urllib.parse import quote
from urllib.request import urlopen

from fontTools.ttLib import TTFont

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / "assets/fonts"
CACHE = ROOT / "build/font-sources"
REVISION = "ea38d571f5afd617cab890d5e86377c75ced3e99"
JINSHU_REVISION = "58b387e4a2c49c38c9113bbccdc64d2486e45829"
JINSHU_FILE = "ChillJinshuSongMedium.otf"
DIGITS = "0123456789.:¥, "


def title_text(obj, keys=()):
    if isinstance(obj, dict):
        return "".join(title_text(value, (*keys, key)) for key, value in obj.items())
    if keys[-1] in ("title", "eyebrow", "label") or "labels" in keys:
        return re.sub(r"{[^}]*}", "", obj)
    return ""


def subset(name, upstream, checksum, characters, axes=None):
    if upstream == JINSHU_FILE:
        source = CACHE / upstream
        path = quote("寒蝉锦书宋Pro_v1.7/" + upstream)
        url = f"https://raw.githubusercontent.com/Warren2060/ChillJinshuSong/{JINSHU_REVISION}/{path}"
    else:
        source = CACHE / (name + ".ttf")
        url = f"https://raw.githubusercontent.com/google/fonts/{REVISION}/ofl/{name}/{quote(upstream)}"
    if not source.exists() or hashlib.sha256(source.read_bytes()).hexdigest() != checksum:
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
        if upstream == JINSHU_FILE:
            with TTFont(result) as font:
                missing = set(characters) - set(map(chr, font.getBestCmap()))
            if missing:
                raise ValueError(f"Missing title glyphs: {sorted(missing)}")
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
    # Merchant headings are data-driven. Include common campus names alongside the fixed titles.
    text += "班车食堂餐厅楼一二三四五六七八九十东西南北区校园交大闵行徐汇张江店超市咖啡面包便利服务中心学生教工窗口饮品小吃"
    characters = "".join(sorted(set(text + DIGITS + "，。！？：、·—（）「」")))
    subset("chilljinshusong", JINSHU_FILE, "bc1d938e727096f9a140046d988489e6816652b886a7fdca02f629445629baa5", characters)
    subset("sourceserif4", "SourceSerif4[opsz,wght].ttf", "97b2d4da6e3cb494b5a1e66ae176914d852ccabef49e0c02c0df25f3e39aca0b", DIGITS, ["wght=500", "opsz=48"])
    subset("inter", "Inter[opsz,wght].ttf", "29160a80ff49ddcab2c97711247e08b1fab27a484a329ce8b813d820dc559031", DIGITS, ["opsz=32", "wght=600"])
