/*
 * allure_emit.h — a minimal single-header allure2 emitter for C test
 * runners (examples/c — openspec: add-example-suites).
 *
 * Proves the Testorama ingest format is runner-agnostic: no framework,
 * no dependency — stdio only, C99. A runner describes each case as an
 * al_case and calls allure_emit(); this header writes the allure2
 * result JSONs (plus attachment files and environment.properties) into
 * the results directory, byte-compatible with what allure-pytest /
 * allure-jest adapters produce:
 *
 *   - `${seq}-${uuid}-result.json` — the seq prefix keeps upload order
 *     chronological (watcher batches upload alphabetically)
 *   - uuid / historyId / testCaseId are DERIVED from the case identity
 *     (FNV-1a digests), so re-runs are deterministic: same input,
 *     same ids, same report
 *   - a retry chain is two emits with the SAME name/params (same
 *     historyId): the failed attempt first, the final outcome second
 *   - attachments are written as `${uuid}-attachment.${ext}` files and
 *     referenced from the result JSON
 *
 * Shape reference: internal/ingest/allure2.go (the parser Testorama
 * runs on every upload); python parity: examples/python/test_demo.py.
 *
 * Usage sketch:
 *
 *   allure_begin(".allure-results");
 *   allure_emit(&(al_case){ .name = "login succeeds",
 *                           .full_name = "Demo > login succeeds",
 *                           .status = "passed" });
 *   allure_finish();  // writes environment.properties
 */

#ifndef ALLURE_EMIT_H
#define ALLURE_EMIT_H

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

/* --- types ----------------------------------------------------------- */

typedef struct {
    const char *name;
    const char *value;
} al_pair; /* label or parameter; arrays are NULL-name terminated */

typedef struct {
    const char *name;    /* attachment display name */
    const char *content; /* bytes to write (NUL-terminated here) */
    const char *type;    /* MIME type, e.g. "text/plain" */
    const char *ext;     /* file extension, e.g. "txt" */
} al_attachment;         /* arrays are NULL-name terminated */

typedef struct {
    const char *name;      /* case name */
    const char *full_name; /* qualified name — the historyId material */
    const char *status;    /* passed | failed | broken | skipped */
    const char *message;   /* statusDetails.message (may be NULL) */
    const al_pair *params; /* parameterized axes (may be NULL) */
    const al_pair *labels; /* allure labels (may be NULL) */
    const al_attachment *attachments; /* (may be NULL) */
    long start_ms;  /* wall clock; 0 = filled by allure_emit */
    long stop_ms;
} al_case;

/* --- state ------------------------------------------------------------ */

static char al_dir[512];
static unsigned al_seq = 0;
static unsigned al_cases = 0;

/* --- digests (deterministic identity) ---------------------------------- */

/* FNV-1a 64-bit. */
static uint64_t al_fnv1a(const char *s, uint64_t h) {
    for (; s && *s; s++) {
        h ^= (unsigned char)*s;
        h *= 1099511628211ULL;
    }
    return h;
}

/* 32 hex chars: two 64-bit FNV lanes (identity, parameters). This IS
 * the historyId/testCaseId — stable across runs, distinct per case and
 * per parameterized variant (same recipe as the python/js suites'
 * sha256(fullName + params), just a lighter hash). */
static void al_history_id(const al_case *c, char out[33]) {
    uint64_t a = al_fnv1a(c->full_name ? c->full_name : c->name, 1469598103934665603ULL);
    uint64_t b = 14695981039346656037ULL;
    if (c->params) {
        for (const al_pair *p = c->params; p->name; p++) {
            b = al_fnv1a(p->name, b);
            b = al_fnv1a("=", b);
            b = al_fnv1a(p->value ? p->value : "", b);
        }
    }
    snprintf(out, 33, "%016llx%016llx", (unsigned long long)a, (unsigned long long)b);
}

/* uuid-shaped (8-4-4-4-12) hex from the history digest + the sequence
 * number — deterministic per file, unique per emit. */
static void al_uuid(const char hist[33], unsigned seq, char out[40]) {
    uint64_t h = al_fnv1a(hist, (uint64_t)seq << 32 | 0x9e3779b97f4a7c15ULL);
    snprintf(out, 40, "%08llx-4%03llx-a%03llx-8%03llx-%012llx",
             (unsigned long long)(h >> 32),
             (unsigned long long)((h >> 16) & 0xfff),
             (unsigned long long)((h >> 32) & 0xfff),
             (unsigned long long)(h & 0xfff),
             (unsigned long long)((h >> 16) & 0xffffffffffffULL));
}

/* --- JSON escaping ----------------------------------------------------- */

static void al_json_string(FILE *f, const char *s) {
    fputc('"', f);
    for (; s && *s; s++) {
        switch (*s) {
        case '"': fputs("\\\"", f); break;
        case '\\': fputs("\\\\", f); break;
        case '\n': fputs("\\n", f); break;
        case '\r': fputs("\\r", f); break;
        case '\t': fputs("\\t", f); break;
        default:
            if ((unsigned char)*s < 0x20) {
                fprintf(f, "\\u%04x", (unsigned char)*s);
            } else {
                fputc(*s, f);
            }
        }
    }
    fputc('"', f);
}

static long al_now_ms(void) {
    return (long)(time(NULL) * 1000); /* second resolution is plenty here */
}

/* --- API --------------------------------------------------------------- */

/* Wipe + create the results dir; call once before the first emit. */
static void allure_begin(const char *results_dir) {
    snprintf(al_dir, sizeof al_dir, "%s", results_dir);
    char cmd[sizeof al_dir * 2 + 32];
    snprintf(cmd, sizeof cmd, "rm -rf '%s' && mkdir -p '%s'", al_dir, al_dir);
    if (system(cmd) != 0) {
        fprintf(stderr, "allure: cannot prepare results dir %s\n", al_dir);
        exit(1);
    }
    al_seq = 0;
    al_cases = 0;
}

/* Write one result file (and its attachment files). */
static void allure_emit(const al_case *c) {
    char hist[33];
    al_history_id(c, hist);

    long stop = c->stop_ms ? c->stop_ms : al_now_ms();
    long start = c->start_ms ? c->start_ms : stop;

    char uuid[40];
    al_uuid(hist, ++al_seq, uuid);

    /* attachment files first, collecting refs into the result JSON */
    char names[8][128];
    const al_attachment *atts[9];
    size_t natts = 0;
    if (c->attachments) {
        for (const al_attachment *a = c->attachments; a->name && natts < 8; a++) {
            char uuid_att[40];
            al_uuid(hist, 1000 + al_seq * 10 + (int)natts, uuid_att);
            snprintf(names[natts], sizeof names[natts], "%s-attachment.%s",
                     uuid_att, a->ext ? a->ext : "txt");
            atts[natts] = a;
            natts++;
        }
    }
    atts[natts] = NULL;
    for (size_t i = 0; i < natts; i++) {
        char path[700];
        snprintf(path, sizeof path, "%s/%s", al_dir, names[i]);
        FILE *af = fopen(path, "w");
        if (!af) {
            fprintf(stderr, "allure: cannot write %s\n", path);
            continue;
        }
        fputs(atts[i]->content ? atts[i]->content : "", af);
        fclose(af);
    }

    char path[700];
    snprintf(path, sizeof path, "%s/%04u-%s-result.json", al_dir, al_seq, uuid);
    FILE *f = fopen(path, "w");
    if (!f) {
        fprintf(stderr, "allure: cannot write %s\n", path);
        exit(1);
    }

    fprintf(f, "{\"uuid\":\"%s\",\"historyId\":\"%s\",\"testCaseId\":\"%s\",\"name\":", uuid, hist, hist);
    al_json_string(f, c->name);
    fputs(",\"fullName\":", f);
    al_json_string(f, c->full_name ? c->full_name : c->name);
    fprintf(f, ",\"status\":\"%s\",\"stage\":\"finished\",\"start\":%ld,\"stop\":%ld",
            c->status, start, stop);
    if (c->message) {
        fputs(",\"statusDetails\":{\"message\":", f);
        al_json_string(f, c->message);
        fputs(",\"trace\":\"\"}", f);
    }

    fputs(",\"parameters\":[", f);
    if (c->params) {
        for (const al_pair *p = c->params; p->name; p++) {
            if (p != c->params) fputc(',', f);
            fputs("{\"name\":", f);
            al_json_string(f, p->name);
            fputs(",\"value\":", f);
            al_json_string(f, p->value ? p->value : "");
            fputc('}', f);
        }
    }
    fputs("],\"labels\":[", f);
    int first_label = 1;
    if (c->labels) {
        for (const al_pair *l = c->labels; l->name; l++) {
            if (!first_label) fputc(',', f);
            first_label = 0;
            fputs("{\"name\":", f);
            al_json_string(f, l->name);
            fputs(",\"value\":", f);
            al_json_string(f, l->value);
            fputc('}', f);
        }
    }
    fputs("],\"attachments\":[", f);
    for (size_t i = 0; i < natts; i++) {
        if (i) fputc(',', f);
        fputs("{\"name\":", f);
        al_json_string(f, atts[i]->name);
        fprintf(f, ",\"source\":\"%s\",\"type\":\"%s\"}", names[i],
                atts[i]->type ? atts[i]->type : "text/plain");
    }
    fputs("]}\n", f);
    fclose(f);
    al_cases++;
}

/* environment.properties — the test-run properties surface (python/js
 * parity). Call once after the last emit. */
static void allure_finish(void) {
    char path[700];
    snprintf(path, sizeof path, "%s/environment.properties", al_dir);
    FILE *f = fopen(path, "w");
    if (!f) return;
    fputs("demo.suite=c-runner\n"
          "demo.seed=deterministic\n"
          "allure.adapter=examples/c allure_emit.h\n"
          "serial_number=SN-DEMO-42\n",
          f);
    fclose(f);
}

static unsigned allure_case_count(void) { return al_cases; }

#endif /* ALLURE_EMIT_H */
