# shellcheck disable=SC2068  # Makefile: make expands these, not the shell
# examples/demo/tests/c — the minimal C example runner (openspec: add-example-suites)
#
#   make            # build + run: emits allure2 JSONs into .allure-results/
#   make clean      # remove the binary + the results dir
#
# No dependencies: cc + make + libc. The runner exits non-zero on
# purpose (the failure palette is the feature) — like the python and js
# example suites.

CC ?= cc
CSTD ?= -std=c99
WARN ?= -Wall -Wextra
OPT ?= -O2
RESULTS ?= .allure-results

.PHONY: all run clean

all: run

test_demo: test_demo.c allure_emit.h
	$(CC) $(CSTD) $(WARN) $(OPT) -o $@ test_demo.c

run: test_demo
	@./test_demo || echo "c-suite: failures are shipped on purpose (the demo palette)"

clean:
	rm -f test_demo
	rm -rf $(RESULTS)
