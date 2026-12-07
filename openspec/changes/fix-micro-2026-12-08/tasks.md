# Tasks: fix-micro-2026-12-08

THE LAWS: the devtool only, its compile capped at four workers (the
recipe's own steps by hand where the recipe would run `pnpm install`:
the lane's `web/node_modules` is the worktree's, symlinked); a PRIVATE
port for the visual cells (8871; never 8891, 8670 or 8895); the styleguide
re-take ONCE, scoped to `styleguide.vis.ts`, every other image restored
by exact pathspec and listed; the defects re-take ONCE, with the masks,
scoped to the two defects cells; `dev lint` ONCE at the end; never the
whole web suite (the master's committed-tree check runs it).

## 1. The list

- [x] 1.1 M-a: the D4 table's P2 cell reworded with the record's exact
      parenthetical. ORACLE: `git grep "1320px rail column" -- openspec/`
      names the cell; the old clause gone. DONE (`99328fcc`).
- [x] 1.2 M-b: the two captions and the section's note (RULED IN) without
      the em dash (punctuation only, the words kept); the four
      TorEntityId baselines re-taken ONCE by the recipe (the web build,
      then the binary, port 8871) and read by eye against their
      predecessors. ORACLE: no em dash in the template; per image the
      change bands cover only the note and the two captions; no other
      baseline moves (twelve drift images restored and listed). DONE
      (`45454d02`).
- [x] 1.3 M-c (RULED IN): the two masks on the defects view, the
      recipe's idiom; the ADDED requirement in `specs/design-system/spec.md`
      (the base spec's build-stamp class); the two defects baselines
      re-taken ONCE with the masks. ORACLE: both cells pass on a fresh
      seed under 0.001 with no snapshot written; the strict ratio before
      (1,887 and 1,856 px; two more seeds 1,818 and 1,789, 1,878 and
      1,826), between (22,569 and 22,622) and after (0 and 0) named per
      theme in the lane's record.
- [x] 1.4 The gates: `cd web && pnpm exec vue-tsc -b`; the LAW specs by
      file (`glyphLaw`, `designSystemLaw`, `reportTypeFloor`); the token
      lint (`bash scripts/token-lint.sh`); the visual cells touched, on
      8871; `bash scripts/check-vocabulary.sh`; `./devtool typos`;
      `dev lint` ONCE at the end; `openspec validate fix-micro-2026-12-08
      --strict` valid.

## 2. The review and the landing

- [x] 2.1 THE ONE REVIEW (A13: GLM's routine tier): the list and the (DONE: GLM-5.4, GREEN with seven verbatim-trivial folds, applied by the master at the landing.)
      implementation together, by mutation on the oracles (M-a's grep,
      M-b's four pairs, M-c's two cells with the masks dropped); its
      record `_work/briefs/review-fix-micro-2026-12-08.round1.md`.
- [x] 2.2 THE MASTER LANDS by strict pathspec (the change's directory, (DONE: three commits cherry-picked and the folds named in the landing commit.)
      the archived design, the section, the four PNGs, the visual spec,
      the two defects PNGs), then re-checks the committed tree: the LAW
      specs by file, the token lint, `dev lint`, the visual cells on a
      private port. C1 re-takes the two defects cells once more after
      this lands.
