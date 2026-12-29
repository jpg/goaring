// SPDX-License-Identifier: Apache-2.0

//! Runs roaring-rs on one input file. It does the same as harness.go, goaring.go
//! and roaring.go, which explain it; encodeInput in prepare.go describes the file.
//!
//! roaring-rs-harness check|time INPUT

use std::hint::black_box;
use std::time::{Duration, Instant};

use roaring::{MultiOps, RoaringBitmap};

const BATCH: usize = 1024;
const GROUP: usize = 4;

struct Input {
    encoded: Vec<Vec<u8>>,
    pairs: Vec<u32>,
    quarters: Vec<u32>,
    probes: Vec<Vec<u32>>,
    sorted: Vec<Vec<u32>>,
    shuffled: Vec<Vec<u32>>,
    targets: Vec<Vec<u32>>,
}

fn read_input(path: &str) -> Input {
    let data = std::fs::read(path).expect("cannot read the input");
    let mut at = 0;
    let mut take = |n: usize| {
        at += n;
        &data[at - n..at]
    };
    let word = |b: &[u8]| u32::from_le_bytes(b.try_into().unwrap());
    let encoded = (0..word(take(4)))
        .map(|_| {
            let n = word(take(4)) as usize;
            take(n.next_multiple_of(4))[..n].to_vec()
        })
        .collect();
    let mut list = || -> Vec<Vec<u32>> {
        (0..word(take(4)))
            .map(|_| {
                let n = word(take(4)) as usize;
                take(4 * n).chunks_exact(4).map(word).collect()
            })
            .collect()
    };
    Input {
        encoded,
        pairs: list().remove(0),
        quarters: list().remove(0),
        probes: list(),
        sorted: list(),
        shuffled: list(),
        targets: list(),
    }
}

#[derive(Clone, Copy, PartialEq)]
enum Answer {
    No,
    Count,
    Full,
}

/// What a test is given each time that it runs.
struct Run {
    answer: Answer,
    /// The time taken by the tests of the reuse class, which keep it themselves.
    measured: Duration,
    sum: u64,
}

fn digest(before: u64, v: u32) -> u64 {
    let h = before.wrapping_add(u64::from(v) + 1).wrapping_mul(0x9e3779b97f4a7c15);
    h ^ h >> 32
}

impl Run {
    fn mix(&mut self, next: u64) {
        self.sum = self.sum.wrapping_mul(31).wrapping_add(next);
    }

    fn add_bytes(&mut self, data: &[u8]) {
        let n = data.len() as u64;
        self.mix(match self.answer {
            Answer::No => 0,
            Answer::Count => n,
            Answer::Full => data.iter().fold(n, |h, &c| h.wrapping_mul(31).wrapping_add(c.into())),
        });
    }

    /// Frees a result, after adding it up if an answer is wanted.
    fn finish(&mut self, b: RoaringBitmap) {
        let b = black_box(b);
        self.mix(match self.answer {
            Answer::No => 0,
            Answer::Count => b.len(),
            Answer::Full => b.iter().fold(b.len(), digest),
        });
    }
}

type Test<'a> = (&'static str, &'static str, &'static str, Box<dyn Fn(&mut Run) + 'a>);

/// A test that makes a new bitmap from each set and the next.
fn made<'a>(
    sets: &'a [RoaringBitmap],
    op: impl Fn(&RoaringBitmap, &RoaringBitmap) -> RoaringBitmap + 'a,
) -> Box<dyn Fn(&mut Run) + 'a> {
    Box::new(move |run| sets.windows(2).for_each(|w| run.finish(op(&w[0], &w[1]))))
}

/// The same in place, on a copy that is not timed.
fn reused<'a>(
    sets: &'a [RoaringBitmap],
    op: impl Fn(&mut RoaringBitmap, &RoaringBitmap) + 'a,
) -> Box<dyn Fn(&mut Run) + 'a> {
    Box::new(move |run| {
        for w in sets.windows(2) {
            let mut a = w[0].clone();
            let start = Instant::now();
            op(&mut a, &w[1]);
            run.measured += start.elapsed();
            run.finish(a);
        }
    })
}

/// A test that makes a bitmap from each item of a list.
fn each<'a, T>(
    items: &'a [T],
    op: impl Fn(&T) -> RoaringBitmap + 'a,
) -> Box<dyn Fn(&mut Run) + 'a> {
    Box::new(move |run| items.iter().for_each(|item| run.finish(op(item))))
}

fn hits(set: &RoaringBitmap, values: &[u32]) -> u64 {
    values.iter().filter(|&&v| set.contains(v)).count() as u64
}

impl Run {
    /// Adds values of an iteration. The answer does not depend on how the values
    /// are divided into batches.
    fn add_batch(&mut self, values: &[u32]) {
        let values = black_box(values);
        if self.answer == Answer::Full {
            self.sum = values.iter().copied().fold(self.sum, digest);
        } else {
            self.sum += values.len() as u64;
        }
    }
}

fn iterate_batches(run: &mut Run, sets: &[RoaringBitmap]) {
    let mut buf = [0; BATCH];
    for b in sets {
        let mut iter = b.iter();
        loop {
            let values = iter.next_many(&mut buf);
            if values.is_empty() {
                break;
            }
            run.add_batch(values);
        }
    }
}

/// In roaring-rs 0.12.0, next_many leaves out the values of a run container that
/// is full: the number of values, 65,536, overflows a u16. It is only timed on
/// data where that does not happen, and otherwise the library has its other calls.
fn next_many_works(sets: &[RoaringBitmap]) -> bool {
    let mut run = Run { answer: Answer::Count, measured: Duration::ZERO, sum: 0 };
    iterate_batches(&mut run, sets);
    run.sum == sets.iter().map(|b| b.len()).sum::<u64>()
}

/// Reads whole sets into memory that is there already.
fn iterate_sets<'a>(
    sets: &'a [RoaringBitmap],
    longest: usize,
    read: impl Fn(&RoaringBitmap, &mut [u32]) + 'a,
) -> Box<dyn Fn(&mut Run) + 'a> {
    let all = std::cell::RefCell::new(vec![0; longest]);
    Box::new(move |run| {
        for b in sets {
            let values = &mut all.borrow_mut()[..b.len() as usize];
            read(b, values);
            run.add_batch(values);
        }
    })
}

fn by_value(b: &RoaringBitmap, values: &mut [u32]) {
    values.iter_mut().zip(b.iter()).for_each(|(slot, v)| *slot = v);
}

fn by_range(b: &RoaringBitmap, mut values: &mut [u32]) {
    let mut iter = b.iter();
    while let Some(range) = iter.next_range() {
        let (part, rest) = values.split_at_mut((range.end() - range.start()) as usize + 1);
        part.iter_mut().zip(*range.start()..).for_each(|(slot, v)| *slot = v);
        values = rest;
    }
}

/// Adds up the first value of the set that is no smaller than each target.
fn skip_ahead(b: &RoaringBitmap, targets: &[u32]) -> u64 {
    let mut sum = 0;
    let mut iter = b.iter();
    let mut at = iter.next();
    for &v in targets {
        if at.is_some_and(|at| at < v) {
            iter.advance_to(v);
            at = iter.next();
        }
        let Some(at) = at else { break };
        sum += u64::from(at);
    }
    sum
}

fn tests<'a>(input: &'a Input, sets: &'a [RoaringBitmap]) -> Vec<Test<'a>> {
    let longest = sets.iter().map(|b| b.len()).max().unwrap_or(0) as usize;
    let load = |data: &Vec<u8>| RoaringBitmap::deserialize_from(&data[..]).unwrap();
    let room = std::cell::RefCell::new(Vec::new());
    let mut tests: Vec<Test> = vec![
        ("new", "and", "&a&&b", made(sets, |a, b| a & b)),
        ("new", "or", "&a|&b", made(sets, |a, b| a | b)),
        ("new", "xor", "&a^&b", made(sets, |a, b| a ^ b)),
        ("new", "andnot", "&a-&b", made(sets, |a, b| a - b)),
        ("reuse", "and", "a&=&b", reused(sets, |a, b| *a &= b)),
        ("reuse", "or", "a|=&b", reused(sets, |a, b| *a |= b)),
        ("reuse", "xor", "a^=&b", reused(sets, |a, b| *a ^= b)),
        ("reuse", "andnot", "a-=&b", reused(sets, |a, b| *a -= b)),
        (
            "reuse",
            "write",
            "serialize_into",
            Box::new(move |run| {
                // Nothing else happens in the timed runs, so the clock is only read once
                // for all of the sets.
                let mut data = room.borrow_mut();
                let start = Instant::now();
                for b in sets {
                    data.clear();
                    data.reserve(b.serialized_size());
                    b.serialize_into(&mut *data).unwrap();
                    run.add_bytes(black_box(&data));
                }
                run.measured += start.elapsed();
            }),
        ),
        (
            "new",
            "count",
            "intersection_len",
            Box::new(move |run| {
                sets.windows(2).for_each(|w| run.mix(w[0].intersection_len(&w[1])))
            }),
        ),
        (
            "new",
            "pairs",
            "&a&&b+&a|&b+intersection_len",
            Box::new(move |run| {
                for pair in input.pairs.chunks_exact(2) {
                    let (a, b) = (&sets[pair[0] as usize], &sets[pair[1] as usize]);
                    run.finish(a & b);
                    run.finish(a | b);
                    run.mix(a.intersection_len(b));
                }
            }),
        ),
        (
            "new",
            "union-of-all",
            "MultiOps::union",
            Box::new(move |run| run.finish(sets.iter().union())),
        ),
        (
            "new",
            "intersection-of-many",
            "MultiOps::intersection",
            Box::new(move |run| {
                sets.chunks_exact(GROUP).for_each(|group| run.finish(group.iter().intersection()))
            }),
        ),
        (
            "new",
            "intersection-of-many",
            "&a&&b+a&=&b,smallest-first",
            Box::new(move |run| {
                for group in sets.chunks_exact(GROUP) {
                    let mut group: [&RoaringBitmap; GROUP] = std::array::from_fn(|i| &group[i]);
                    group.sort_by_cached_key(|b| b.len());
                    let mut b = group[0] & group[1];
                    for next in &group[2..] {
                        if b.is_empty() {
                            break;
                        }
                        b &= *next;
                    }
                    run.finish(b);
                }
            }),
        ),
        ("new", "iterate", "Iter::next_range", iterate_sets(sets, longest, by_range)),
        ("new", "iterate", "Iter::next", iterate_sets(sets, longest, by_value)),
        (
            "new",
            "skip-ahead",
            "Iter::advance_to+next",
            Box::new(move |run| {
                sets.iter().zip(&input.targets).for_each(|(b, v)| run.sum += skip_ahead(b, v))
            }),
        ),
        (
            "new",
            "lookup",
            "contains",
            Box::new(move |run| sets.iter().for_each(|b| run.sum += hits(b, &input.quarters))),
        ),
        (
            "new",
            "random-lookup",
            "contains",
            Box::new(move |run| {
                sets.iter().zip(&input.probes).for_each(|(b, values)| run.sum += hits(b, values))
            }),
        ),
        (
            "new",
            "build-sorted",
            "from_sorted_iter",
            each(&input.sorted, |ids| {
                RoaringBitmap::from_sorted_iter(ids.iter().copied()).unwrap()
            }),
        ),
        (
            "new",
            "build-shuffled",
            "from_iter",
            each(&input.shuffled, |ids| ids.iter().copied().collect()),
        ),
        (
            "new",
            "build-shuffled",
            "sort_unstable+from_sorted_iter",
            each(&input.shuffled, |ids| {
                let mut ids = ids.clone();
                ids.sort_unstable();
                RoaringBitmap::from_sorted_iter(ids).unwrap()
            }),
        ),
        (
            "new",
            "write",
            "serialize_into",
            Box::new(move |run| {
                for b in sets {
                    let mut data = Vec::with_capacity(b.serialized_size());
                    b.serialize_into(&mut data).unwrap();
                    let data = black_box(data);
                    run.add_bytes(&data);
                }
            }),
        ),
        ("new", "load", "deserialize_from", each(&input.encoded, load)),
        // It cannot point into the bytes, so it loads them.
        ("new", "open", "deserialize_from", each(&input.encoded, load)),
    ];
    if next_many_works(sets) {
        tests.push((
            "new",
            "iterate",
            "Iter::next_many",
            Box::new(|run| iterate_batches(run, sets)),
        ));
    }
    tests
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let timed = match &args[..] {
        [_, mode, _] if mode == "time" => true,
        [_, mode, _] if mode == "check" => false,
        _ => panic!("usage: roaring-rs-harness check|time INPUT"),
    };
    let ms = std::env::var("BENCH_MS").ok().and_then(|v| v.parse().ok()).filter(|&ms| ms > 0);
    let target = Duration::from_millis(ms.unwrap_or(8));
    let input = read_input(&args[2]);
    let sets: Vec<_> = input
        .encoded
        .iter()
        .map(|data| RoaringBitmap::deserialize_from(&data[..]).unwrap())
        .collect();

    for (class, name, call, body) in tests(&input, &sets) {
        let go = |answer, repetitions: u64| {
            let mut run = Run { answer, measured: Duration::ZERO, sum: 0 };
            let start = Instant::now();
            for _ in 0..repetitions {
                body(&mut run);
            }
            let took = start.elapsed();
            black_box(run.sum);
            (run.sum, if class == "reuse" { run.measured } else { took }, took)
        };
        let (answer, _, _) = go(if timed { Answer::Count } else { Answer::Full }, 1);
        print!("{class} {name} {call} {answer}");
        if timed {
            // Once to see how long it takes, and then five passes. If it takes long,
            // two passes of one repetition, and the first run is one of them.
            let (_, first, once) = go(Answer::No, 1);
            if once > target / 2 {
                print!(" 1 {} {}", first.as_nanos(), go(Answer::No, 1).1.as_nanos());
            } else {
                let repetitions = (target.as_nanos() / 5 / once.as_nanos().max(1)).max(1) as u64;
                print!(" {repetitions}");
                for _ in 0..5 {
                    print!(" {}", go(Answer::No, repetitions).1.as_nanos());
                }
            }
        }
        println!();
    }
}
