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
    "group": 'return p.IsMember("DE", "EU")',
    "historic": '_, ok := p.ByCode("SUHH"); return ok',
    "holidays": 'return len(p.ByCountry("BR", 2026)) > 0',
    "locale": '_, ok := p.ByLanguage("pt"); return ok',
    "names": '_, ok := p.Country("BR", "pt"); return ok',
    "names.locale": '_, ok := p.CountryByName("Brasil", "pt"); return ok',
    "names.any": '_, ok := p.CountryByAnyName("Brasil"); return ok',
    "phone": '_, err := p.ParseE164("+5511961234567"); return err == nil',
    "preferences": '_, ok := p.ByCountry("BR"); return ok',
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
    fmt.Println(start.HeapAlloc, cold.Nanoseconds(), first.TotalAlloc-start.TotalAlloc,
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
        source.write_text("package main\n" + imports + main +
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


def report(previous, current):
    """Compare stripped binaries and allocations, plus approximate timings."""
    columns = ["binary_B", "init_B", "cold_B", "cold_ns", "warm_ns", "warm_B"]
    print("### Consumer performance compared with the first parent")
    print("Positive changes mean higher costs. Timings vary with runner load.")
    print("Values in bold grew by at least 15% and exceeded the noise floor.")
    print()
    print("| Case | Binary | Init bytes | Cold bytes | Cold time | Warm time | Warm bytes |")
    print("|---|---:|---:|---:|---:|---:|---:|")
    floors = [4096, 4096, 4096, 100_000, 1000, 16]
    before = {row["case"]: row for row in csv.DictReader(previous)}
    for row in csv.DictReader(current):
        name = row["case"]
        if name == "baseline":
            continue
        cells = [name]
        for key, floor in zip(columns, floors):
            old, new = int(before[name][key]), int(row[key])
            change = f"{(new-old)/old:+.1%}" if old else ("0" if not new else f"+{new}")
            if new >= old * 1.15 and new-old >= floor:
                change = f"**{change}**"
            cells.append(change)
        print("| " + " | ".join(cells) + " |")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--report", nargs=2, type=argparse.FileType("r"),
                        metavar=("BEFORE", "AFTER"))
    args = parser.parse_args()
    if args.report:
        report(*args.report)
        return
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow("case binary_B init_us init_B start_heap_B cold_ns cold_B "
                    "retained_B warm_ns warm_B warm_allocs".split())
    with TemporaryDirectory() as temp:
        for key, code in CASES.items():
            writer.writerow(measure(Path(temp), key, code))
            sys.stdout.flush()


if __name__ == "__main__":
    main()
