// SPDX-License-Identifier: Apache-2.0
//
// Runs CRoaring on one input file. It does the same as harness.go, goaring.go and
// roaring.go, which explain it; encodeInput in prepare.go describes the file.
//
//   croaring check|time INPUT

#include <fcntl.h>
#include <inttypes.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <time.h>

#include "roaring.h"

#define BATCH 1024
#define GROUP 4

typedef roaring_bitmap_t bitmap;

typedef struct {
  uint32_t n;
  const uint32_t *v;
} item;

typedef struct {
  uint32_t n;
  item *at;
} list;

static list encoded, pairs, quarters, probes, sorted, shuffled, targets;  // the input
static bitmap **sets;
static uint32_t *everything;  // room for the largest set

static enum { NO_ANSWER, COUNT_ANSWER, FULL_ANSWER } answer;
static uint64_t measured;  // time taken by the tests of the reuse class

static void check(bool ok, const char *what) {
  if (!ok) {
    fprintf(stderr, "croaring: failed: %s\n", what);
    exit(1);
  }
}

static uint64_t now(void) {
  struct timespec t;
  clock_gettime(CLOCK_MONOTONIC, &t);
  return (uint64_t)t.tv_sec * 1000000000 + (uint64_t)t.tv_nsec;
}

static uint64_t mix(uint64_t sum, uint64_t next) { return sum * 31 + next; }

static uint64_t digest(uint64_t before, uint32_t v) {
  uint64_t h = (before + v + 1) * 0x9e3779b97f4a7c15;
  return h ^ h >> 32;
}

static bool add_value(uint32_t v, void *sum) {
  *(uint64_t *)sum = digest(*(uint64_t *)sum, v);
  return true;
}

// Frees a result, after adding it up if an answer is wanted.
static uint64_t finish(bitmap *b) {
  uint64_t sum = 0;
  if (answer != NO_ANSWER) {
    sum = roaring_bitmap_get_cardinality(b);
    if (answer == FULL_ANSWER) roaring_iterate(b, add_value, &sum);
  }
  roaring_bitmap_free(b);
  return sum;
}

typedef bitmap *(*make_op)(const bitmap *, const bitmap *);
typedef void (*inplace_op)(bitmap *, const bitmap *);

static uint64_t made(make_op op) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i + 1 < encoded.n; i++) sum = mix(sum, finish(op(sets[i], sets[i + 1])));
  return sum;
}

static uint64_t and_new(void) { return made(roaring_bitmap_and); }
static uint64_t or_new(void) { return made(roaring_bitmap_or); }
static uint64_t xor_new(void) { return made(roaring_bitmap_xor); }
static uint64_t andnot_new(void) { return made(roaring_bitmap_andnot); }

// In place, on a copy that is not timed.
static uint64_t reused(inplace_op op) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i + 1 < encoded.n; i++) {
    bitmap *a = roaring_bitmap_copy(sets[i]);
    uint64_t start = now();
    op(a, sets[i + 1]);
    measured += now() - start;
    sum = mix(sum, finish(a));
  }
  return sum;
}

static uint64_t and_reuse(void) { return reused(roaring_bitmap_and_inplace); }
static uint64_t or_reuse(void) { return reused(roaring_bitmap_or_inplace); }
static uint64_t xor_reuse(void) { return reused(roaring_bitmap_xor_inplace); }
static uint64_t andnot_reuse(void) { return reused(roaring_bitmap_andnot_inplace); }

static uint64_t count(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i + 1 < encoded.n; i++)
    sum = mix(sum, roaring_bitmap_and_cardinality(sets[i], sets[i + 1]));
  return sum;
}

static uint64_t random_pairs(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i < pairs.at[0].n; i += 2) {
    const bitmap *a = sets[pairs.at[0].v[i]], *b = sets[pairs.at[0].v[i + 1]];
    sum = mix(sum, finish(roaring_bitmap_and(a, b)));
    sum = mix(sum, finish(roaring_bitmap_or(a, b)));
    sum = mix(sum, roaring_bitmap_and_cardinality(a, b));
  }
  return sum;
}

static uint64_t or_many(void) {
  return finish(roaring_bitmap_or_many(encoded.n, (const bitmap **)sets));
}

static uint64_t or_many_heap(void) {
  return finish(roaring_bitmap_or_many_heap(encoded.n, (const bitmap **)sets));
}

// There is no call for this. The first intersection is a new bitmap, and the
// others are in place.
static uint64_t intersect(bitmap *const *group) {
  bitmap *b = roaring_bitmap_and(group[0], group[1]);
  for (int j = 2; j < GROUP && !roaring_bitmap_is_empty(b); j++)
    roaring_bitmap_and_inplace(b, group[j]);
  return finish(b);
}

static uint64_t and_many(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i + GROUP <= encoded.n; i += GROUP) sum = mix(sum, intersect(sets + i));
  return sum;
}

static uint64_t and_many_smallest(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i + GROUP <= encoded.n; i += GROUP) {
    bitmap *group[GROUP];
    uint64_t size[GROUP];
    for (int j = 0; j < GROUP; j++) {
      bitmap *b = sets[i + j];
      uint64_t n = roaring_bitmap_get_cardinality(b);
      int k = j;
      for (; k > 0 && size[k - 1] > n; k--) {
        size[k] = size[k - 1];
        group[k] = group[k - 1];
      }
      size[k] = n;
      group[k] = b;
    }
    sum = mix(sum, intersect(group));
  }
  return sum;
}

static uint64_t add_batch(uint64_t sum, const uint32_t *v, uint64_t n) {
  if (answer != FULL_ANSWER) return sum + n;
  for (uint64_t i = 0; i < n; i++) sum = digest(sum, v[i]);
  return sum;
}

static uint64_t iterate_read(void) {
  uint64_t sum = 0;
  uint32_t buf[BATCH], n;
  for (uint32_t i = 0; i < encoded.n; i++) {
    roaring_uint32_iterator_t it;
    roaring_iterator_init(sets[i], &it);
    while ((n = roaring_uint32_iterator_read(&it, buf, BATCH)) > 0) sum = add_batch(sum, buf, n);
  }
  return sum;
}

static uint64_t iterate_array(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i < encoded.n; i++) {
    uint64_t n = roaring_bitmap_get_cardinality(sets[i]);
    roaring_bitmap_to_uint32_array(sets[i], everything);
    sum = add_batch(sum, everything, n);
  }
  return sum;
}

static uint64_t skip_ahead(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i < encoded.n; i++) {
    roaring_uint32_iterator_t it;
    roaring_iterator_init(sets[i], &it);
    for (uint32_t j = 0; j < targets.at[i].n && it.has_value; j++) {
      uint32_t v = targets.at[i].v[j];
      if (it.current_value < v && !roaring_uint32_iterator_move_equalorlarger(&it, v)) break;
      sum += it.current_value;
    }
  }
  return sum;
}

static uint64_t lookup(void) {
  uint64_t hits = 0;
  for (uint32_t i = 0; i < encoded.n; i++)
    for (uint32_t j = 0; j < quarters.at[0].n; j++)
      hits += roaring_bitmap_contains(sets[i], quarters.at[0].v[j]);
  return hits;
}

static uint64_t random_lookup(void) {
  uint64_t hits = 0;
  for (uint32_t i = 0; i < encoded.n; i++)
    for (uint32_t j = 0; j < probes.at[i].n; j++)
      hits += roaring_bitmap_contains(sets[i], probes.at[i].v[j]);
  return hits;
}

static uint64_t random_lookup_bulk(void) {
  uint64_t hits = 0;
  for (uint32_t i = 0; i < encoded.n; i++) {
    roaring_bulk_context_t context = {0};
    for (uint32_t j = 0; j < probes.at[i].n; j++)
      hits += roaring_bitmap_contains_bulk(sets[i], &context, probes.at[i].v[j]);
  }
  return hits;
}

static uint64_t build(const list *ids) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i < ids->n; i++)
    sum = mix(sum, finish(roaring_bitmap_of_ptr(ids->at[i].n, ids->at[i].v)));
  return sum;
}

static uint64_t build_sorted(void) { return build(&sorted); }
static uint64_t build_shuffled(void) { return build(&shuffled); }

static int compare(const void *a, const void *b) {
  uint32_t x = *(const uint32_t *)a, y = *(const uint32_t *)b;
  return (x > y) - (x < y);
}

static uint64_t build_qsort(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i < shuffled.n; i++) {
    size_t n = shuffled.at[i].n;
    uint32_t *v = malloc(4 * n + 4);
    memcpy(v, shuffled.at[i].v, 4 * n);
    qsort(v, n, 4, compare);
    sum = mix(sum, finish(roaring_bitmap_of_ptr(n, v)));
    free(v);
  }
  return sum;
}

static uint64_t digest_bytes(const char *data, size_t n) {
  uint64_t h = answer == NO_ANSWER ? 0 : n;
  if (answer == FULL_ANSWER)
    for (size_t j = 0; j < n; j++) h = h * 31 + (uint8_t)data[j];
  return h;
}

static uint64_t write_bytes(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i < encoded.n; i++) {
    size_t n = roaring_bitmap_portable_size_in_bytes(sets[i]);
    char *data = malloc(n);
    roaring_bitmap_portable_serialize(sets[i], data);
    sum = mix(sum, digest_bytes(data, n));
    free(data);
  }
  return sum;
}

// Over the bytes of the set before. Nothing else happens in the timed runs, so the
// clock is only read once for all of the sets.
static uint64_t write_reuse(void) {
  static char *data;
  static size_t room;
  uint64_t sum = 0, start = now();
  for (uint32_t i = 0; i < encoded.n; i++) {
    size_t n = roaring_bitmap_portable_size_in_bytes(sets[i]);
    if (n > room) {
      free(data);
      data = malloc(room = n);
    }
    roaring_bitmap_portable_serialize(sets[i], data);
    sum = mix(sum, digest_bytes(data, n));
  }
  measured += now() - start;
  return sum;
}

static uint64_t load(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i < encoded.n; i++) {
    bitmap *b = roaring_bitmap_portable_deserialize_safe((const char *)encoded.at[i].v,
                                                         encoded.at[i].n);
    check(b && roaring_bitmap_internal_validate(b, NULL), "load");
    sum = mix(sum, finish(b));
  }
  return sum;
}

static uint64_t open_bytes(void) {
  uint64_t sum = 0;
  for (uint32_t i = 0; i < encoded.n; i++) {
    bitmap *b = roaring_bitmap_portable_deserialize_frozen((const char *)encoded.at[i].v);
    check(b && roaring_bitmap_internal_validate(b, NULL), "open");
    sum = mix(sum, finish(b));
  }
  return sum;
}

static const struct {
  const char *class, *name, *call;
  uint64_t (*body)(void);
} tests[] = {
    {"new", "and", "and", and_new},
    {"new", "or", "or", or_new},
    {"new", "xor", "xor", xor_new},
    {"new", "andnot", "andnot", andnot_new},
    {"reuse", "and", "and_inplace", and_reuse},
    {"reuse", "or", "or_inplace", or_reuse},
    {"reuse", "xor", "xor_inplace", xor_reuse},
    {"reuse", "andnot", "andnot_inplace", andnot_reuse},
    {"reuse", "write", "portable_serialize", write_reuse},
    {"new", "count", "and_cardinality", count},
    {"new", "pairs", "and+or+and_cardinality", random_pairs},
    {"new", "union-of-all", "or_many", or_many},
    {"new", "union-of-all", "or_many_heap", or_many_heap},
    {"new", "intersection-of-many", "and+and_inplace", and_many},
    {"new", "intersection-of-many", "and+and_inplace,smallest-first", and_many_smallest},
    {"new", "iterate", "iterator_read", iterate_read},
    {"new", "iterate", "to_uint32_array", iterate_array},
    {"new", "skip-ahead", "move_equalorlarger", skip_ahead},
    {"new", "lookup", "contains", lookup},
    {"new", "random-lookup", "contains", random_lookup},
    {"new", "random-lookup", "contains_bulk", random_lookup_bulk},
    {"new", "build-sorted", "of_ptr", build_sorted},
    {"new", "build-shuffled", "of_ptr", build_shuffled},
    {"new", "build-shuffled", "qsort+of_ptr", build_qsort},
    {"new", "write", "portable_serialize", write_bytes},
    {"new", "load", "portable_deserialize_safe+internal_validate", load},
    {"new", "open", "portable_deserialize_frozen+internal_validate", open_bytes},
};

// Reads the next list. If its lengths are in bytes, the items are padded.
static const uint32_t *read_list(const uint32_t *at, list *l, bool bytes) {
  l->n = *at++;
  l->at = malloc(sizeof(item) * l->n);
  for (uint32_t i = 0; i < l->n; i++) {
    uint32_t n = *at++;
    l->at[i] = (item){n, at};
    at += bytes ? (n + 3) / 4 : n;
  }
  return at;
}

static void read_input(const char *path) {
  int f = open(path, O_RDONLY);
  struct stat s;
  check(f >= 0 && fstat(f, &s) == 0, path);
  const uint32_t *at =
      mmap(NULL, (size_t)s.st_size, PROT_READ, MAP_PRIVATE | MAP_POPULATE, f, 0);
  check(at != MAP_FAILED, path);
  at = read_list(at, &encoded, true);
  list *rest[] = {&pairs, &quarters, &probes, &sorted, &shuffled, &targets};
  for (int i = 0; i < 6; i++) at = read_list(at, rest[i], false);

  uint64_t largest = 0;
  sets = malloc(sizeof *sets * encoded.n);
  for (uint32_t i = 0; i < encoded.n; i++) {
    sets[i] = roaring_bitmap_portable_deserialize_safe((const char *)encoded.at[i].v,
                                                       encoded.at[i].n);
    check(sets[i] != NULL, "reading the sets");
    uint64_t n = roaring_bitmap_get_cardinality(sets[i]);
    if (n > largest) largest = n;
  }
  everything = calloc(largest + 1, 4);
}

// Repeats a test, and returns the time that counts and all of the time.
static uint64_t pass(size_t i, uint64_t repetitions, uint64_t *wall) {
  static volatile uint64_t sink;
  measured = 0;
  uint64_t start = now();
  for (uint64_t r = 0; r < repetitions; r++) sink = tests[i].body();
  (void)sink;
  *wall = now() - start;
  return strcmp(tests[i].class, "reuse") == 0 ? measured : *wall;
}

int main(int argc, char **argv) {
  bool timed = argc == 3 && strcmp(argv[1], "time") == 0;
  check(timed || (argc == 3 && strcmp(argv[1], "check") == 0), "usage: croaring check|time INPUT");
  const char *ms = getenv("BENCH_MS");
  uint64_t target = (ms && atoi(ms) > 0 ? (uint64_t)atoi(ms) : 8) * 1000000;
  read_input(argv[2]);

  for (size_t i = 0; i < sizeof tests / sizeof *tests; i++) {
    answer = timed ? COUNT_ANSWER : FULL_ANSWER;
    printf("%s %s %s %" PRIu64, tests[i].class, tests[i].name, tests[i].call, tests[i].body());
    answer = NO_ANSWER;
    if (timed) {
      // Once to see how long it takes, and then five passes. If it takes long, two
      // passes of one repetition, and the first run is one of them.
      uint64_t once, wall, first = pass(i, 1, &once);
      if (once > target / 2) {
        printf(" 1 %" PRIu64 " %" PRIu64, first, pass(i, 1, &wall));
      } else {
        uint64_t repetitions = target / 5 / (once ? once : 1);
        if (repetitions == 0) repetitions = 1;
        printf(" %" PRIu64, repetitions);
        for (int k = 0; k < 5; k++) printf(" %" PRIu64, pass(i, repetitions, &wall));
      }
    }
    printf("\n");
    fflush(stdout);
  }
  return 0;
}
