# The defect list, the test cases under a defect, the issue lifecycle

## Why (the owner, 2026-11-21, verbatim; image _work/defect-ux-2/6-list-current.png)

1. THE ROW: "Defect list is not good yet. The ID is not a badge. Add
   'name' on the 2nd lane and the info as subtitle:
   [DFC-XXYYZZ] Open * 1x * last seen * ...
   Defect description...."
2. THE ACTIVE STATE: "Active state style is different. Make sure you
   use a common design language, use the same css styles for
   activating something from a list, use same style as when a Test is
   selected."
3. GROUP BY: "The group by should be buttons if enough space."
4. THE MERGE-STRAY: "After I merged to defects a new suggestion came
   with the name 6922e4af09851e6435cf5b12, this looks wrong."
   (Root-cause hypothesis: the merge leaves occurrences no merged
   signature covers; the new suggestion's title falls back to the
   fingerprint hash. Fix BOTH: the title derives from the occurrence's
   message head (never a bare hash), and the merge flow absorbs/asks
   for a pattern covering the union.)
5. TEST CASES UNDER A DEFECT: "When I go to Test cases under a defect
   I just see the id, e.g. ce00372f83b629e2cdb29bc54, use proper
   short ULID badge and name as well. Probably hierarchy as well."
6. THE ISSUE LIFECYCLE: "When I manually add an issue I don't want
   just to remove it, there should be a closed button as well (maybe
   I have multiple issues to a defect, and some might be already
   closed, but the issue is not resolved yet)."

## What Changes

The registry rows (badge + facts line 1, the title as line 2), the
list-active design language unified with the test-selection style,
the group-by control as buttons when space allows, the merge-stray
root-caused and fixed (hash titles forbidden; the merge pattern
union), the defect's test-cases list with short-ULID badges + names +
hierarchy, and the manual issue's open/closed lifecycle (multiple
issues per defect; closed issues stay visible until removed).
