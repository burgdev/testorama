# Oracle fixtures — allure3 cucumberjson reader tests

These JSON fixtures are copied VERBATIM from the Allure 3 repository's
cucumberjson reader test resources:

    https://github.com/allure-framework/allure3/tree/main/
    packages/reader/test/resources/cucumberjsondata/

They are the parity oracle for this plugin's mapping (openspec:
add-format-plugins-2): `cucumberjson_test.go` pins Testorama's
conversion against the same expectations allure3's reader tests assert
(names/fullName composition, step naming placeholders, the status map,
fixed per-status messages, traces, attachment naming/typing, CSV
quoting, tags, backgrounds).

License: Apache License 2.0 (allure-framework/allure3). Retrieved
2026-11-07 from the `main` branch.
