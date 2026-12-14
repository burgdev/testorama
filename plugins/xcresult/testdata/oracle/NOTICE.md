# Oracle fixtures — allure3 xcresult reader tests

These `.xcresult` bundles are derived from the Allure 3 repository's
xcresult reader test resources:

    https://github.com/allure-framework/allure3/tree/main/
    packages/reader/test/resources/xcresultdata/

They are the parity oracle for this plugin's mapping (openspec:
add-format-plugins-2): `xcresult_test.go` pins Testorama's conversion
against the same expectations allure3's reader tests assert (statuses,
failure aggregation messages, traces, activity nesting, attachment
naming/typing/payloads, labels, parameters, links).

**Compaction note**: each bundle's `database.sqlite3` was re-dumped
into a 512-byte-page database (the originals ship 4096-byte pages);
rows, schema and foreign-key relationships are IDENTICAL (verified
programmatically at compaction time — row counts per table and every
FK edge). Attachment `Data/` payload stores are copied verbatim where
the oracle's pins need them.

License: Apache License 2.0 (allure-framework/allure3). Retrieved
2026-11-07 from the `main` branch.
