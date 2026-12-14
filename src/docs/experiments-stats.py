
import csv
import sys
from datetime import datetime
from pathlib import Path

import numpy as np
from scipy import stats

ALPHA = 0.05
BOUNDS = {"detect_s": 15.0, "recover_s": 60.0}  
PALLET = 25.0  # a pallet leaves every 25 s: an outage of 25 s means no delay

path = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).with_name("experiment-results-freeze-fix.csv")
rows = list(csv.DictReader(open(path, newline="")))
crash = [r for r in rows if r["scenario"].startswith("crash")]
freeze = [r for r in rows if r["scenario"].startswith("freeze")]


def col(rs, key):
    return np.array([float(r[key]) for r in rs])


def scenarios(rs):
    return sorted({r["scenario"] for r in rs}, key=[r["scenario"] for r in rows].index)


print(f"Input: {path} ({len(rows)} runs)")
print(f"Passed: {sum(r['result'] == 'pass' for r in rows)} of {len(rows)}, "
      f"pans lost: {col(rows, 'pans_lost').sum():.0f}\n")

# 1. Descriptive statistics (Table: median (max) per treatment)
print("1. Median (max) in seconds")
for name, g in [("Crash (all controllers)", crash)] + [(s, [r for r in freeze if r["scenario"] == s]) for s in scenarios(freeze)]:
    cells = "  ".join(f"{k}={np.median(col(g, k)):.2f} ({col(g, k).max():.2f})" for k in ["detect_s", "recover_s", "outage_s"])
    print(f"   {name:24s} n={len(g):3d}  {cells}")

# 2. Normality: Shapiro-Wilk. p < alpha means "not normal", so we use medians and rank-based tests.
print("\n2. Shapiro-Wilk normality test (p < 0.05: not normally distributed)")
for name, g in [("crash", crash), ("freeze", freeze)]:
    for k in BOUNDS:
        w, p = stats.shapiro(col(g, k))
        print(f"   {name:6s} {k:9s} W = {w:.2f}, p = {p:.1e}")

# 3. H_det and H_rec: one-sided Wilcoxon signed-rank test of the median against the bound,
#    plus the worst case and the rule of three (0 violations in n runs: true rate < 3/n at 95 %).
print("\n3. H_det / H_rec: one-sided Wilcoxon signed-rank (H1: median below the bound)")
for name, g in [("crash", crash), ("freeze", freeze)]:
    for k, bound in BOUNDS.items():
        x = col(g, k)
        p = stats.wilcoxon(x - bound, alternative="less").pvalue
        bad = int(np.sum(x > bound))
        print(f"   {name:6s} {k:9s} max {x.max():5.2f} of {bound:.0f} s, violations {bad}, "
              f"p = {p:.1e} -> {'reject H0' if p < ALPHA else 'keep H0'}; "
              f"rule of three: violation rate < {3 / len(x):.1%}")

# 4. Crash and freeze detection do not overlap
print(f"\n4. Detection ranges: crash {col(crash, 'detect_s').min():.2f}-{col(crash, 'detect_s').max():.2f} s, "
      f"freeze {col(freeze, 'detect_s').min():.2f}-{col(freeze, 'detect_s').max():.2f} s")

# 5. H_loc: Kruskal-Wallis on outage_s over the crashed controllers, and over the freeze treatments
print("\n5. H_loc: Kruskal-Wallis on outage_s (H1: the outage depends on which controller fails)")
for name, g in [("crash locations", crash), ("freeze treatments", freeze)]:
    groups = [col([r for r in g if r["scenario"] == s], "outage_s") for s in scenarios(g)]
    h, p = stats.kruskal(*groups)
    print(f"   {name:17s} H = {h:.1f}, df = {len(groups) - 1}, p = {p:.1e} -> {'reject H0' if p < ALPHA else 'keep H0'}")

# 6. Cost of a crash: delay = outage_s minus the 25 s pallet rhythm (outage_s has 5 s resolution)
out = col(crash, "outage_s")
print(f"\n6. Crashes with the next pallet on time (outage <= {PALLET + 1:.0f} s): {np.sum(out <= PALLET + 1)} of {len(out)}")
start = datetime.fromisoformat(rows[0]["timestamp"].replace("Z", "+00:00"))
for r in crash:
    if float(r["outage_s"]) > PALLET + 6:
        t = datetime.fromisoformat(r["timestamp"].replace("Z", "+00:00"))
        print(f"   {r['scenario']:15s} run {r['run']:>2s}: outage {float(r['outage_s']):5.1f} s "
              f"(+{float(r['outage_s']) - PALLET:.0f} s), {(t - start).total_seconds() / 60:.0f} min after the first run")
        