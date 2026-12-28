## 1. The cures

- [x] 1.1 `test-view-results-first.e2e.ts`: the axe cell states 60 s
- [x] 1.2 `testRunReport.spec.ts`: every view is unmounted after its cell
- [x] 1.3 `refreshStates.spec.ts`: the late parts preloaded; the hanging cell
      moves a loaded row and asserts the read was asked
- [x] 1.4 `scripts/wait-own-server.sh`, called by `_journey-serve`

## 2. Proofs

- [x] 2.1 Item 1: the four cells alone, and the two at 1440 beside another
      journey file
- [x] 2.2 Item 2: no timer of the report spec pending at the file's end (four
      before); the mutant is the live dot drawn on every run (three cells red)
- [x] 2.3 Item 3: the file 5 of 5 alone, the cell alone, and the whole run; the
      mutant is the loading guard without its row count
- [x] 2.4 Item 4: a stranger on the port is refused; a free port serves
