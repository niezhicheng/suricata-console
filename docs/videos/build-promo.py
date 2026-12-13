#!/usr/bin/env python3
"""Build Suricata Console promo MP4s (ZH/EN) without ffmpeg drawtext."""
from __future__ import annotations

import shutil
import subprocess
import tempfile
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[2]
SHOTS = ROOT / "docs" / "screenshots"
CONTACT = ROOT / "docs" / "contact" / "wechat-qr.jpg"
OUT = ROOT / "docs" / "videos"
FONT = "/System/Library/Fonts/Hiragino Sans GB.ttc"
W, H, FPS = 1920, 1080, 30
HOLD = 3.8


def font(size: int) -> ImageFont.FreeTypeFont:
    return ImageFont.truetype(FONT, size=size, index=0)


def fit_shot(path: Path) -> Image.Image:
    img = Image.open(path).convert("RGB")
    canvas = Image.new("RGB", (W, H), (11, 18, 32))
    ratio = min(W / img.width, H / img.height)
    nw, nh = int(img.width * ratio), int(img.height * ratio)
    resized = img.resize((nw, nh), Image.Resampling.LANCZOS)
    canvas.paste(resized, ((W - nw) // 2, (H - nh) // 2))
    return canvas


def caption(canvas: Image.Image, text: str) -> Image.Image:
    out = canvas.copy()
    draw = ImageDraw.Draw(out, "RGBA")
    draw.rectangle((0, H - 120, W, H), fill=(11, 18, 32, 200))
    draw.text((48, H - 78), text, font=font(40), fill=(255, 255, 255, 255))
    return out.convert("RGB")


def title_card(lines: list[tuple[str, int, tuple[int, int, int]]], seconds: float, dir_: Path, prefix: str) -> None:
    img = Image.new("RGB", (W, H), (11, 18, 32))
    draw = ImageDraw.Draw(img)
    # vertical stack centered
    metrics = []
    total_h = 0
    for text, size, _ in lines:
        f = font(size)
        bbox = draw.textbbox((0, 0), text, font=f)
        tw, th = bbox[2] - bbox[0], bbox[3] - bbox[1]
        metrics.append((text, f, tw, th, _))
        total_h += th + 28
    y = (H - total_h) // 2
    for text, f, tw, th, color in metrics:
        draw.text(((W - tw) // 2, y), text, font=f, fill=color)
        y += th + 28
    n = max(1, int(seconds * FPS))
    for i in range(n):
        img.save(dir_ / f"{prefix}_{i:05d}.png")


def end_card(lines: list[tuple[str, int, tuple[int, int, int]]], seconds: float, dir_: Path, prefix: str) -> None:
    img = Image.new("RGB", (W, H), (11, 18, 32))
    draw = ImageDraw.Draw(img)
    y = 180
    for text, size, color in lines:
        f = font(size)
        draw.text((64, y), text, font=f, fill=color)
        y += size + 28
    if CONTACT.exists():
        qr = Image.open(CONTACT).convert("RGB")
        qr = qr.resize((320, int(320 * qr.height / qr.width)), Image.Resampling.LANCZOS)
        img.paste(qr, (W - qr.width - 64, H - qr.height - 64))
    n = max(1, int(seconds * FPS))
    for i in range(n):
        img.save(dir_ / f"{prefix}_{i:05d}.png")


def shot_frames(src: Path, label: str, dir_: Path, prefix: str) -> None:
    base = caption(fit_shot(src), label)
    n = max(1, int(HOLD * FPS))
    # slight zoom by cropping progressively
    for i in range(n):
        z = 1.0 + 0.04 * (i / max(1, n - 1))
        cw, ch = int(W / z), int(H / z)
        left = (W - cw) // 2
        top = (H - ch) // 2
        frame = base.crop((left, top, left + cw, top + ch)).resize((W, H), Image.Resampling.LANCZOS)
        frame.save(dir_ / f"{prefix}_{i:05d}.png")


def encode(frames_dir: Path, pattern: str, out: Path) -> None:
    subprocess.run(
        [
            "ffmpeg",
            "-y",
            "-framerate",
            str(FPS),
            "-i",
            str(frames_dir / pattern),
            "-c:v",
            "libx264",
            "-pix_fmt",
            "yuv420p",
            "-preset",
            "fast",
            "-crf",
            "20",
            "-movflags",
            "+faststart",
            str(out),
        ],
        check=True,
    )


def build(lang: str) -> Path:
    with tempfile.TemporaryDirectory(prefix="sc-promo-") as td:
        tdir = Path(td)
        if lang == "zh":
            title_card(
                [
                    ("Suricata Console", 86, (91, 140, 255)),
                    ("开源 Suricata 可视化管控台", 44, (255, 255, 255)),
                    ("DPDK · NUMA · 告警研判 · 规则管理", 30, (168, 179, 207)),
                ],
                4.5,
                tdir,
                "a",
            )
            shots = [
                ("00-login.png", "登录 · Login"),
                ("01-overview.png", "概览 · Overview"),
                ("02-engine.png", "引擎 / NUMA 绑核 · Engine"),
                ("02b-engine-dpdk.png", "DPDK 环境 · Hugepage / vfio"),
                ("03-alerts.png", "告警研判 · Alerts"),
                ("04-rules.png", "规则管理 · Rules"),
                ("05-logs.png", "引擎日志 · Logs"),
            ]
            end_card(
                [
                    ("GitHub", 48, (91, 140, 255)),
                    ("github.com/niezhicheng/suricata-console", 34, (255, 255, 255)),
                    ("Release v0.1.0 可下载二进制", 30, (168, 179, 207)),
                    ("扫码加微信交流（右下角）", 30, (168, 179, 207)),
                ],
                6.0,
                tdir,
                "z",
            )
            out = OUT / "suricata-console-promo-zh.mp4"
        else:
            title_card(
                [
                    ("Suricata Console", 86, (91, 140, 255)),
                    ("Open-source Suricata web console", 40, (255, 255, 255)),
                    ("DPDK · NUMA affinity · Alerts · Rules", 28, (168, 179, 207)),
                ],
                4.5,
                tdir,
                "a",
            )
            shots = [
                ("00-login.png", "Login"),
                ("01-overview.png", "Overview"),
                ("02-engine.png", "Engine / NUMA affinity"),
                ("02b-engine-dpdk.png", "DPDK / Hugepage / vfio"),
                ("03-alerts.png", "Alert triage"),
                ("04-rules.png", "Rules"),
                ("05-logs.png", "Engine logs"),
            ]
            end_card(
                [
                    ("GitHub", 48, (91, 140, 255)),
                    ("github.com/niezhicheng/suricata-console", 34, (255, 255, 255)),
                    ("Release v0.1.0 binaries available", 30, (168, 179, 207)),
                    ("WeChat QR (bottom-right) for CN support", 28, (168, 179, 207)),
                ],
                6.0,
                tdir,
                "z",
            )
            out = OUT / "suricata-console-promo-en.mp4"

        for idx, (name, label) in enumerate(shots, start=1):
            shot_frames(SHOTS / name, label, tdir, f"b{idx}")

        # rename all into sequential frames
        seq = tdir / "seq"
        seq.mkdir()
        i = 0
        for p in sorted(tdir.glob("a_*.png")) + sorted(tdir.glob("b*_*.png")) + sorted(tdir.glob("z_*.png")):
            shutil.copy(p, seq / f"frame_{i:05d}.png")
            i += 1
        encode(seq, "frame_%05d.png", out)
        return out


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    zh = build("zh")
    en = build("en")
    print(zh, zh.stat().st_size)
    print(en, en.stat().st_size)
    subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", str(zh)],
        check=False,
    )


if __name__ == "__main__":
    main()
