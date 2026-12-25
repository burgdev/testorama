# testruns Specification (delta)

## ADDED Requirements

### Requirement: A run read stamps the run
Every run-scoped read SHALL stamp the run's access (the storage capability's
requirement "The access stamp" carries the column, the cadence and the flush):
the run detail, the result list, the results tree, the failure groups, the
report status, the compare read (both runs it names), the run's artifacts list
and body, the result's document and attachments list, and the report
viewer family — the shell, the style data, the tree
data, the synthesized data files, the attachment entries and the per-result
viewer. The stamp SHALL land where the handler resolves the run: a request
answered from a memoized snapshot, an ETag or a 304 still stamps; a miss or a
refusal stamps nothing; one request stamps the run once, whatever it reads. A
listing SHALL stamp nothing (the runs list answers many runs; a case history is
the case's surface, not the run's), and the live stream stamps nothing (a live
run is TTL-exempt).

#### Scenario: The detail read stamps the run
- **WHEN** an authorized reader opens a run's detail and the flush lands
- **THEN** the run's stamp carries the read's time (unix seconds), and the runs
  list read before it stamped nothing

#### Scenario: The report's attachments stamp the run, its blobs and its packs
- **WHEN** the report viewer serves a run's attachment (a blob or a pack member)
- **THEN** the run is stamped by the request and the blob or pack by the byte
  plane — one request, one run stamp, the objects it served

#### Scenario: A denied read and a miss stamp nothing
- **WHEN** a principal without the run's scope requests the run's detail, or the
  id is unknown
- **THEN** no stamp lands: the refusal and the miss resolved nothing
