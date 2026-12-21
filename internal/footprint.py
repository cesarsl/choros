"""Run from the module root with Python 3 and Go. Emit medians as CSV."""
import argparse
import csv
import os
from pathlib import Path
import re
from statistics import median
import subprocess
import sys
from tempfile import TemporaryDirectory

MODULE_DECL = re.compile(r"^module\s+(\S+)\s*$", re.M)


def module_path(directory=Path.cwd()):
    go_mod = directory / "go.mod"
    match = MODULE_DECL.search(go_mod.read_text(encoding="utf-8"))
    if not match:
        raise ValueError(f"module declaration not found in {go_mod}")
    return match.group(1)


MODULE = module_path()
CASES = {
    "baseline": "return true",
    "choros": '_, ok := p.ByAlpha2("BR"); return ok',
    "address": '_, ok := p.ByCountry("BR"); return ok',
    "currency": '_, ok := p.ByCode("BRL"); return ok',
    "geo": 'return p.SharesBorder("BR", "AR")',
    "geo.nearest": 'c, _ := p.Nearest(choros.Coordinates{Latitude: 35.6762, Longitude: 139.6503}); return c.Alpha2 == "JP"',
    "group": 'return p.IsMember("DE", "EU")',
    "historic": '_, ok := p.ByCode("SUHH"); return ok',
    "holidays": 'return len(p.ByCountry("BR", 2026)) > 0',
    "locale": '_, ok := p.ByLanguage("pt"); return ok',
    "names": '_, ok := p.Country("BR", "pt"); return ok',
    "names.alias": '_, ok := p.Country("BR", "por-BR"); return ok',
    "names.locale": '_, ok := p.CountryByName("Brasil", "pt"); return ok',
    "names.any": '_, ok := p.CountryByAnyName("Brasil"); return ok',
    "phone": '_, err := p.ParseE164("+5511961234567"); return err == nil',
    "preferences": '_, ok := p.ByCountry("BR"); return ok',
    "preferences.days": 'return !p.AddBusinessDays("US", time.Date(2024, 1, 5, 9, 0, 0, 0, time.UTC), 30).IsZero()',
    "subdivision": '_, ok := p.ByCode("BR-SP"); return ok',
    "timezone": '_, ok := p.ByID("America/Sao_Paulo"); return ok',
    "travel": '_, ok := p.ByCountry("BR"); return ok',
    "search.code": 'return len(p.Countries("BR")) > 0',
    "search.countries": 'return len(p.Countries("Brazli")) > 0',
    "search.currencies": 'return len(p.Currencies("Real brasileiro")) > 0',
    "search.subdivisions": 'return len(p.Subdivisions("São Paulo", "BR")) > 0',
    "search.timezones": 'return len(p.Timezones("São Paulo")) > 0',
    "search.languages": 'return len(p.Languages("alemao")) > 0',
    "search.scripts": 'return len(p.Scripts("cirilico")) > 0',
    "search.groups": 'return len(p.Groups("Uniao Europeia")) > 0',
}

PROBE = """
import ("runtime"; "time"; "fmt")
func main() {
    var start, first, live, end runtime.MemStats
    runtime.GC()
    runtime.ReadMemStats(&start)
    t := time.Now()
    if !lookup() { panic("miss") }
    cold := time.Since(t)
    runtime.ReadMemStats(&first)
    runtime.GC()
    runtime.ReadMemStats(&live)
    const n = 200
    t = time.Now()
    for range n {
        if !lookup() { panic("miss") }
    }
    warm := time.Since(t)
    runtime.ReadMemStats(&end)
    fmt.Println(start.HeapAlloc, cold.Nanoseconds(), first.TotalAlloc-start.TotalAlloc, first.Mallocs-start.Mallocs,
        int64(live.HeapAlloc)-int64(start.HeapAlloc), warm.Nanoseconds()/n,
        (end.TotalAlloc-live.TotalAlloc)/n, (end.Mallocs-live.Mallocs)/n)
}
"""
BARE = 'func main() { if !lookup() { panic("miss") } }\n'
ENV = dict(os.environ, GOMAXPROCS="1", CGO_ENABLED="0")
INIT = re.compile(
    r"^init " + re.escape(MODULE) + r"(?:/\S+)? @\S+ ms, ([0-9.]+) ms clock, (\d+) bytes",
    re.M,
)


def measure(directory, name, body):
    package = name.split(".")[0]
    path = MODULE if package == "choros" else MODULE + "/" + package
    imports = "" if package == "baseline" else f'import p "{path}"\n'
    source = directory / "main.go"
    binary = directory / "consumer"

    def build(main):
        extra = ""
        if name == "geo.nearest":
            extra = f'import choros "{MODULE}"\n'
        elif name == "preferences.days" and main == BARE:
            extra = 'import "time"\n'
        source.write_text("package main\n" + imports + extra + main +
                          "func lookup() bool { " + body + " }\n")
        subprocess.run(["go", "build", "-trimpath", "-ldflags=-s -w",
                        "-o", binary, source], env=ENV, check=True)

    build(BARE)
    size = binary.stat().st_size
    init = []
    for _ in range(7):
        run = subprocess.run([binary], env=dict(ENV, GODEBUG="inittrace=1"),
                             capture_output=True, text=True, check=True)
        rows = INIT.findall(run.stderr)
        init.append((round(sum(float(ms) for ms, _ in rows) * 1000),
                     sum(int(b) for _, b in rows)))
    build(PROBE)
    trials = [list(map(int, subprocess.check_output([binary], env=ENV).split()))
              for _ in range(7)]
    return [name, size, *map(median, zip(*init)), *map(median, zip(*trials))]


# A regression must meet both the relative threshold and the noise floor.
# Timing is reported separately from the enforceable size and allocation limits.
METRICS = [
    ("binary_B", "Binary", 4096),
    ("init_B", "Init bytes", 4096),
    ("cold_B", "Cold bytes", 4096),
    ("cold_allocs", "Cold allocs", 16),
    ("warm_B", "Warm bytes", 16),
    ("warm_allocs", "Warm allocs", 1),
    ("cold_ns", "Cold time", 100_000),
    ("warm_ns", "Warm time", 1000),
]


def read_cases(stream):
    cases = {}
    for row in csv.DictReader(stream):
        name = row["case"]
        if name in cases:
            raise ValueError(f"duplicate case: {name}")
        cases[name] = row
    if not cases.keys() - {"baseline"}:
        raise ValueError("empty consumer report")
    return cases


def report(previous, current):
    before, after = read_cases(previous), read_cases(current)
    if before.keys() != after.keys():
        raise ValueError(f"unmatched cases: {sorted(before.keys() ^ after.keys())}")
    print("### Consumer performance compared with the first parent")
    print("Bold values grew at least 15% and reached the noise floor. Timings are advisory.")
    print()
    print("| Case | " + " | ".join(label for _, label, _ in METRICS) + " |")
    print("|---|" + "---:|" * len(METRICS))
    failures = []
    for name, row in after.items():
        if name == "baseline":
            continue
        cells = [name]
        for key, label, floor in METRICS:
            old, new = int(before[name][key]), int(row[key])
            change = f"{(new-old)/old:+.1%}" if old else ("0" if not new else f"+{new}")
            if new * 100 >= old * 115 and new - old >= floor:
                change = f"**{change}**"
                if not key.endswith("_ns"):
                    failures.append(f"{name} {label}: {old} -> {new}")
            cells.append(change)
        print("| " + " | ".join(cells) + " |")
    return failures


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--report", nargs=2, type=argparse.FileType("r"),
                        metavar=("BEFORE", "AFTER"))
    parser.add_argument("--check", action="store_true", help="fail on size or allocation regressions")
    args = parser.parse_args()
    if args.check and not args.report:
        parser.error("--check requires --report")
    if args.report:
        failures = report(*args.report)
        if args.check and failures:
            sys.exit("Consumer regressions:\n" + "\n".join(failures))
        return
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow("case binary_B init_us init_B start_heap_B cold_ns cold_B cold_allocs "
                    "retained_B warm_ns warm_B warm_allocs".split())
    with TemporaryDirectory() as temp:
        for key, code in CASES.items():
            writer.writerow(measure(Path(temp), key, code))
            sys.stdout.flush()


if __name__ == "__main__":
    main()
