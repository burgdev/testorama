/*
 * engine_shim.c — the Testorama JS detector engine shim.
 *
 * One command module on top of quickjs-ng's core (libquickjs only,
 * no quickjs-libc): the host (wazero) drives a small i32/i64-free
 * ABI over exported functions, passing strings as (ptr,len) pairs
 * in the module's linear memory (allocated via the exported
 * malloc/free), and reads results back through the tjs_out/tjs_err
 * windows.
 *
 * The ONE non-WASI import is env.should_interrupt — the host's
 * deterministic interrupt callback. QuickJS's interpreter AND its
 * regex engine poll it between operations (the revision pin exists
 * for exactly this); the answer decides JS_InterruptHandler, so a
 * runaway loop or catastrophic regex is killed by the host, never
 * by a wall clock inside the sandbox (the WASI clock is a constant
 * by the determinism law).
 *
 * Vendored with: quickjs-ng v0.18.0 (d7215b0ad3fc2c562e8317fd9bca058fd4863804)
 * built by wasi-sdk-34 — see ../README.md for the reproducible recipe.
 */

#include <stdlib.h>
#include <string.h>

#include "quickjs.h"

/* The host interrupt callback: non-zero = interrupt (JS_InterruptHandler
 * semantics — the interpreter and the regex engine call it between ops). */
__attribute__((import_module("env"), import_name("should_interrupt")))
extern int host_should_interrupt(void);

#define TJS_MAX_CTX 4

static JSRuntime *g_rt;
static JSContext *g_ctx[TJS_MAX_CTX];

/* Out/err windows: malloc'd copies, replaced per call, freed on replace
 * and on dispose. The host reads them (ptr+len) right after the call. */
static char *g_out;
static size_t g_out_len;
static char *g_err;
static size_t g_err_len;

static void tjs_set_out(const void *p, size_t n) {
    free(g_out);
    g_out = NULL;
    g_out_len = 0;
    if (p && n) {
        g_out = (char *)malloc(n);
        if (g_out) {
            memcpy(g_out, p, n);
            g_out_len = n;
        }
    }
}

static void tjs_set_err(const char *p, size_t n) {
    free(g_err);
    g_err = NULL;
    g_err_len = 0;
    if (p && n) {
        g_err = (char *)malloc(n);
        if (g_err) {
            memcpy(g_err, p, n);
            g_err_len = n;
        }
    }
}

/* quickjs's own allocators (js_malloc) are for its internal objects;
 * the out windows are plain malloc so their lifetimes are ours. */

static int tjs_interrupt(JSContext *ctx, void *opaque) {
    (void)ctx;
    (void)opaque;
    return host_should_interrupt() ? 1 : 0;
}

/* ---- lifecycle ---- */

__attribute__((export_name("tjs_rt_init")))
int tjs_rt_init(int32_t memory_limit, int32_t stack_limit) {
    if (g_rt)
        return 0; /* already up (idempotent re-init is a host retry) */
    g_rt = JS_NewRuntime();
    if (!g_rt)
        return -1;
    if (memory_limit > 0)
        JS_SetMemoryLimit(g_rt, (size_t)memory_limit);
    if (stack_limit > 0)
        JS_SetMaxStackSize(g_rt, (size_t)stack_limit);
    JS_SetInterruptHandler(g_rt, tjs_interrupt, NULL);
    return 0;
}

__attribute__((export_name("tjs_rt_dispose")))
void tjs_rt_dispose(void) {
    for (int i = 0; i < TJS_MAX_CTX; i++) {
        if (g_ctx[i]) {
            JS_FreeContext(g_ctx[i]);
            g_ctx[i] = NULL;
        }
    }
    if (g_rt) {
        JS_FreeRuntime(g_rt);
        g_rt = NULL;
    }
    tjs_set_out(NULL, 0);
    tjs_set_err(NULL, 0);
}

/* ---- contexts (one JSContext = one purity boundary) ---- */

__attribute__((export_name("tjs_ctx_new")))
int tjs_ctx_new(void) {
    if (!g_rt)
        return -1;
    int slot = -1;
    for (int i = 0; i < TJS_MAX_CTX; i++) {
        if (!g_ctx[i]) {
            slot = i;
            break;
        }
    }
    if (slot < 0)
        return -1;
    JSContext *ctx = JS_NewContext(g_rt);
    if (!ctx)
        return -1;
    g_ctx[slot] = ctx;
    return slot;
}

__attribute__((export_name("tjs_ctx_free")))
void tjs_ctx_free(int32_t slot) {
    if (slot >= 0 && slot < TJS_MAX_CTX && g_ctx[slot]) {
        JS_FreeContext(g_ctx[slot]);
        g_ctx[slot] = NULL;
    }
}

/* ---- error capture ---- */

/* Renders an exception (with its stack when present) into g_err. */
static int tjs_capture_exception(JSContext *ctx, JSValueConst exc) {
    const char *msg = JS_ToCString(ctx, exc);
    if (msg) {
        tjs_set_err(msg, strlen(msg));
        JS_FreeCString(ctx, msg);
    } else {
        tjs_set_err("<unrepresentable exception>", 29);
    }
    return -1;
}

/* ---- eval / compile / bytecode ---- */

__attribute__((export_name("tjs_ctx_eval")))
int tjs_ctx_eval(int32_t slot, int32_t src_ptr, int32_t src_len, int32_t flags) {
    if (slot < 0 || slot >= TJS_MAX_CTX || !g_ctx[slot])
        return -2;
    JSContext *ctx = g_ctx[slot];
    /* The parser contract (quickjs.c: "'input' must be zero terminated
     * i.e. input[input_len] = '\0'") is the HOST's to honor: the
     * (ptr,len) protocol carries len+1 bytes with the NUL at [len]. */
    JSValue r = JS_EvalThis(ctx, JS_UNDEFINED, (const char *)(uintptr_t)src_ptr,
                            (size_t)src_len, "<detector>", (int)flags);
    if (JS_IsException(r))
        return tjs_capture_exception(ctx, JS_GetException(ctx));
    JS_FreeValue(ctx, r);
    return 0;
}

/* Compile-only eval, serialized as bytecode into the out window:
 * the host caches the blob and tjs_ctx_eval_bytecode's it into every
 * fresh context — the parse-once purity arm. */
__attribute__((export_name("tjs_ctx_compile")))
int tjs_ctx_compile(int32_t slot, int32_t src_ptr, int32_t src_len) {
    if (slot < 0 || slot >= TJS_MAX_CTX || !g_ctx[slot])
        return -2;
    JSContext *ctx = g_ctx[slot];
    JSValue r = JS_EvalThis(ctx, JS_UNDEFINED, (const char *)(uintptr_t)src_ptr,
                            (size_t)src_len, "<detector>",
                            JS_EVAL_FLAG_COMPILE_ONLY);
    if (JS_IsException(r))
        return tjs_capture_exception(ctx, JS_GetException(ctx));
    size_t bsize = 0;
    uint8_t *buf = JS_WriteObject(ctx, &bsize, r, JS_WRITE_OBJ_BYTECODE);
    JS_FreeValue(ctx, r);
    if (!buf)
        return tjs_capture_exception(ctx, JS_GetException(ctx));
    tjs_set_out(buf, bsize);
    js_free(ctx, buf);
    return 0;
}

__attribute__((export_name("tjs_ctx_eval_bytecode")))
int tjs_ctx_eval_bytecode(int32_t slot, int32_t bc_ptr, int32_t bc_len) {
    if (slot < 0 || slot >= TJS_MAX_CTX || !g_ctx[slot])
        return -2;
    JSContext *ctx = g_ctx[slot];
    JSValue obj = JS_ReadObject(ctx, (const uint8_t *)(uintptr_t)bc_ptr,
                                (size_t)bc_len, JS_READ_OBJ_BYTECODE);
    if (JS_IsException(obj))
        return tjs_capture_exception(ctx, JS_GetException(ctx));
    JSValue r = JS_EvalFunction(ctx, obj); /* consumes obj */
    if (JS_IsException(r))
        return tjs_capture_exception(ctx, JS_GetException(ctx));
    JS_FreeValue(ctx, r);
    return 0;
}

/* ---- the purity arms ---- */

/* Freeze globalThis (the frozen-globalThis purity arm: after the
 * script's own eval, no assignment can stick state between calls). */
__attribute__((export_name("tjs_ctx_freeze")))
int tjs_ctx_freeze(int32_t slot) {
    static const char freeze_src[] =
        "Object.freeze(globalThis);"
        "Object.freeze(globalThis.key||function(){});";
    if (slot < 0 || slot >= TJS_MAX_CTX || !g_ctx[slot])
        return -2;
    JSContext *ctx = g_ctx[slot];
    JSValue r = JS_EvalThis(ctx, JS_UNDEFINED, freeze_src,
                            sizeof(freeze_src) - 1, "<freeze>", 0);
    if (JS_IsException(r))
        return tjs_capture_exception(ctx, JS_GetException(ctx));
    JS_FreeValue(ctx, r);
    return 0;
}

/* Call a global function by name with ONE string argument; the
 * string result lands in the out window. The host loops this per
 * result — key(result) — the batch is never shown to user code. */
__attribute__((export_name("tjs_ctx_call")))
int tjs_ctx_call(int32_t slot, int32_t fn_ptr, int32_t fn_len,
                 int32_t arg_ptr, int32_t arg_len) {
    if (slot < 0 || slot >= TJS_MAX_CTX || !g_ctx[slot])
        return -2;
    JSContext *ctx = g_ctx[slot];
    if (!fn_ptr) {
        tjs_set_err("missing function name", 21);
        return -1;
    }
    JSValue global = JS_GetGlobalObject(ctx);
    JSValue fn = JS_GetPropertyStr(ctx, global, (const char *)(uintptr_t)fn_ptr);
    if (JS_IsException(fn) || !JS_IsFunction(ctx, fn)) {
        JS_FreeValue(ctx, fn);
        JS_FreeValue(ctx, global);
        tjs_set_err("function not found on globalThis", 33);
        return -1;
    }
    JSValueConst argv[1];
    argv[0] = JS_NewStringLen(ctx, (const char *)(uintptr_t)arg_ptr,
                              (size_t)arg_len);
    JSValue r = JS_Call(ctx, fn, JS_UNDEFINED, 1, argv);
    JS_FreeValue(ctx, argv[0]);
    JS_FreeValue(ctx, fn);
    if (JS_IsException(r)) {
        int rc = tjs_capture_exception(ctx, JS_GetException(ctx));
        JS_FreeValue(ctx, global);
        return rc;
    }
    size_t n = 0;
    const char *s = JS_ToCStringLen(ctx, &n, r);
    JS_FreeValue(ctx, r);
    JS_FreeValue(ctx, global);
    if (!s) {
        tjs_set_err("result is not a string", 22);
        return -1;
    }
    tjs_set_out(s, n);
    JS_FreeCString(ctx, s);
    return 0;
}

/* ---- out/err windows ---- */

__attribute__((export_name("tjs_out_ptr")))
int32_t tjs_out_ptr(void) {
    return g_out ? (int32_t)(uintptr_t)g_out : 0;
}

__attribute__((export_name("tjs_out_len")))
int32_t tjs_out_len(void) {
    return (int32_t)g_out_len;
}

__attribute__((export_name("tjs_err_ptr")))
int32_t tjs_err_ptr(void) {
    return g_err ? (int32_t)(uintptr_t)g_err : 0;
}

__attribute__((export_name("tjs_err_len")))
int32_t tjs_err_len(void) {
    return (int32_t)g_err_len;
}

/* Command module: an empty _start (instantiation only); every real
 * entry point is an export the host calls by name. */
int main(void) {
    return 0;
}
