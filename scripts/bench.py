"""Compare two Git commits with the same TextMate fixtures and Go toolchain."""

import argparse
import csv
from decimal import Decimal
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parents[1]
SUITES = [
    ("engine", ".", "^Benchmark(Regexcmp|Search.*|StringProcessing)$"),
    ("helpers", "./helpers", "^Benchmark(Index.*|IsASCII|DecodeString_ASCII)$"),
    ("textmate", ".", "^BenchmarkTextMate$"),
]


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()


def build(ref, dest, env):
    dest.mkdir()
    with tempfile.TemporaryFile() as archive:
        subprocess.run(["git", "archive", ref], cwd=ROOT, stdout=archive, check=True)
        archive.seek(0)
        subprocess.run(["tar", "-x", "-C", dest], stdin=archive, check=True)

    # Run the identical workload even on commits predating the new suite.
    for name in ("textmate_benchmark_test.go", "testdata/textmate/searches.json"):
        (dest / name).parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(ROOT / name, dest / name)
    for package in {suite[1] for suite in SUITES}:
        subprocess.run(["go", "test", "-c", "-o", dest / package / "bench.test", package],
                       cwd=dest, env=env, check=True)


def measure(dest, output, args, env):
    for name, package, pattern in SUITES:
        duration = args.textmate_time if name == "textmate" else args.time
        command = ["./bench.test", "-test.run=^$", "-test.bench=" + pattern,
                   "-test.benchmem", "-test.benchtime=" + duration]
        result = subprocess.check_output(command, cwd=dest / package, env=env, text=True)
        if not re.search(r"^Benchmark", result, re.M):
            raise RuntimeError(f"No results for {name} in {dest}")
        with output.open("a") as f:
            f.write(result)


def report(rows, base, head, count):
    lines = [
        "### TextMate search performance",
        "",
        f"Compared `{base[:10]}` with `{head[:10]}` in {count} interleaved pairs.",
        "Each batch replays 18 searches. Lower times are better.",
        "",
        "| Grammar | Base µs | Head µs | Change | p-value |",
        "|---|---:|---:|---:|---:|",
    ]
    timings = {}
    warnings = []
    unit = None
    for row in rows:
        if len(row) != 7:
            continue
        name, old, _, new, _, delta, stats = row
        if not name:
            unit = old
            continue
        if unit != "sec/op" or not name.startswith("TextMate/"):
            continue
        lang = name.split("/")[1].split("-")[0]
        if not re.fullmatch("[a-zA-Z]+", lang) or lang in timings:
            raise ValueError(f"Unexpected benchmark {name}")
        before, after = float(old), float(new)
        timings[lang] = after
        # benchstat emits ~ for insignificant differences. Use that decision
        # instead of testing a rounded p-value against alpha a second time.
        change = (after / before - 1) * 100
        p = stats.split()[0].removeprefix("p=")
        lines.append(f"| {lang} | {before*1e6:.3f} | {after*1e6:.3f} | {change:+.2f}% | {p} |")
        if delta != "~" and Decimal(new) > Decimal(old) * Decimal("1.05"):
            warnings.append(lang)
    if set(timings) != {"TSX", "TypeScript", "CPP", "HTML", "JSON"}:
        raise ValueError("Expected all five TextMate comparisons")
    lines.extend(["", "Significant slowdowns above 5% (p < 0.05) are advisory."])
    if warnings:
        lines.append("Review " + ", ".join(warnings) + ".")
    else:
        lines.append("No grammar crossed both thresholds.")
    return "\n".join(lines) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("base")
    parser.add_argument("head", nargs="?", default="HEAD")
    parser.add_argument("--output", type=Path, default=ROOT / "benchmarks")
    parser.add_argument("--count", type=int, default=10)
    parser.add_argument("--time", default="50ms")
    parser.add_argument("--textmate-time", default="200ms")
    args = parser.parse_args()
    if args.count < 2:
        parser.error("use at least two sample pairs")
    out = args.output.resolve()
    out.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOWORK="off", CGO_ENABLED="0", GOMAXPROCS="1")
    commits = {label: git("rev-parse", "--verify", "--end-of-options", ref + "^{commit}")
               for label, ref in [("base", args.base), ("head", args.head)]}
    with tempfile.TemporaryDirectory() as tmp:
        for label, sha in commits.items():
            print(f"Building {label} {sha}", flush=True)
            build(sha, Path(tmp) / label, env)
            (out / label).write_text("")
        for i in range(args.count):
            print(f"Pair {i+1}/{args.count}", flush=True)
            for label in commits:
                measure(Path(tmp) / label, out / label, args, env)

    for fmt in ("text", "csv"):
        with (out / f"benchstat.{fmt}").open("w") as f:
            subprocess.run(["benchstat", "-alpha", "0.05", "-format", fmt, "base", "head"],
                           cwd=out, stdout=f, check=True)
    with (out / "benchstat.csv").open() as f:
        summary = report(csv.reader(f), commits["base"], commits["head"], args.count)
    (out / "report.md").write_text(summary)
    print(summary)


if __name__ == "__main__":
    main()
