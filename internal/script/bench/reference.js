/*
 * The reference detector script (add-js-detector-runtime, the spike):
 * parse, normalize, group-shape keying — the realistic middle of the
 * purity API. The host calls key(<result-json>) once per result; the
 * batch is never shown to this code.
 *
 * The logic mirrors the Go fingerprint normalizer's shape
 * (internal/triage/fingerprint.go): NormalizeLine (trim, lowercase,
 * uuid/hex/number/timestamp/duration -> stable tokens, strip quotes,
 * collapse whitespace), the ordered DISTINCT surviving trace frames
 * with vendor/stdlib frames dropped, and length-prefixed key parts.
 * It is a reference WORKLOAD for the spike, not a byte-compatible
 * port — the builtins stay Go.
 */

'use strict';

var MSG_LINES = 1;   // M: leading message lines in the key
var FRAME_LINES = 3; // N: distinct surviving trace frames in the key

// The normalizer's replacement tokens (order matters: longest/most
// specific first so shorter patterns never eat a longer match).
var RE_UUID = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi;
var RE_EPOCH = /\b1[6-9]\d{13}\b|\b1[6-9]\d{11}\b|\b1[6-9]\d{9}\b|\b1[6-9]\d{8}\b/g;
var RE_ISO = /\b\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(:\d{2})?(\.\d+)?(Z|[+-]\d{2}:?\d{2})?/g;
var RE_HEX0X = /\b0x[0-9a-f]+\b/gi;
var RE_HEXRUN = /\b[0-9a-f]{12,}\b/gi;
var RE_DUR = /\b\d+(\.\d+)?\s*(ms|µs|us|ns|s)\b/g;
var RE_NUM = /\b\d+(\.\d+)?\b/g;
var RE_QUOTE = /['"`]/g;
var RE_SPACES = /\s+/g;

// The vendor/stdlib exclusion heuristics (a representative slice of
// the Go DefaultExclude families, matched against the RAW line).
var EXCLUDES = [
  /node_modules/,
  /node:internal\//,
  /site-packages/,
  /\.venv\//,
  /\/(usr|usr\/local)\/lib\/python3\..*(pytest|_pytest|unittest|pluggy|click)\//,
  /sun\.reflect/,
  /jdk\.internal/,
  /java\.base\//,
  /\bjava\.base@/,
  /org\.junit/,
  /org\.testng/,
  /kotlin\.jvm/,
  /^\s*at scala\./,
  /\borg\.scalatest/,
  /\.sbt\//,
  /\.ivy2\//,
  /\/\.cache\/coursier\//,
  /\/go\/pkg\/mod\//,
  /go\/src\/(testing|runtime)\//,
  /\/rust\/lib\//,
  /\.cargo\//,
  /panicking\.rs/,
  /Microsoft\.NET\/Framework/,
  /Microsoft\.NETCore\.App\//,
  /xunit\.runner/,
  /swiftdoccstring/, // swift toolchain tails
  /dart:\w+\/\w+\.dart/,
];

function normalizeLine(line) {
  var s = line.trim().toLowerCase();
  if (s === '') return '';
  s = s.replace(RE_UUID, '<uuid>');
  s = s.replace(RE_EPOCH, '<ts>');
  s = s.replace(RE_ISO, '<ts>');
  s = s.replace(RE_HEX0X, '<hex>');
  s = s.replace(RE_HEXRUN, '<hex>');
  s = s.replace(RE_DUR, '<dur>');
  s = s.replace(RE_NUM, '<n>');
  s = s.replace(RE_QUOTE, '');
  s = s.replace(RE_SPACES, ' ');
  return s;
}

function isExcluded(rawLine) {
  for (var i = 0; i < EXCLUDES.length; i++) {
    if (EXCLUDES[i].test(rawLine)) return true;
  }
  return false;
}

// The ordered DISTINCT surviving normalized trace frames: vendor/
// stdlib frames dropped, duplicates collapsed (repetition never
// burns the window budget).
function survivingFrames(trace) {
  var seen = {};
  var out = [];
  var lines = trace.split('\n');
  for (var i = 0; i < lines.length; i++) {
    var norm = normalizeLine(lines[i]);
    if (norm === '' || seen[norm]) continue;
    if (isExcluded(lines[i])) continue;
    seen[norm] = true;
    out.push(norm);
    if (out.length >= FRAME_LINES) break;
  }
  return out;
}

function messageLines(message) {
  var out = [];
  var lines = message.split('\n');
  for (var i = 0; i < lines.length && i < MSG_LINES; i++) {
    out.push(normalizeLine(lines[i]));
  }
  return out;
}

// The group-shape key: length-prefixed parts (no prefix ambiguity),
// status + message lines + surviving frames.
function partsJoin(parts) {
  var out = '';
  for (var i = 0; i < parts.length; i++) {
    out += parts[i].length + ':' + parts[i];
  }
  return out;
}

function key(resultJson) {
  var r;
  try {
    r = JSON.parse(resultJson);
  } catch (e) {
    return 'malformed:<n>';
  }
  if (typeof r !== 'object' || r === null) return 'malformed:<n>';
  var parts = [String(r.status || 'unknown')];
  var msg = String(r.message || '');
  var trace = String(r.trace || '');
  var ml = messageLines(msg);
  for (var i = 0; i < ml.length; i++) parts.push(ml[i]);
  var fr = survivingFrames(trace);
  for (var j = 0; j < fr.length; j++) parts.push(fr[j]);
  return partsJoin(parts);
}
