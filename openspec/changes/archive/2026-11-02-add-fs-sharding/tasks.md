## 1. Sharding

- [x] 1.1 fs backend put/get/list fanout + GC sweep walk (256 subdirs) + traversal
      tests; ref column carries the full path (verify put-if-absent dedup still
      keyed on hash, not path)
- [x] 1.2 storage.go layout doc + docs backup guidance; quota usage queries
      unaffected (they read the ledger/DB, not the tree)
- [x] 1.3 Review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
