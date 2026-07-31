# evaldiff

Compare two eval runs exported as JSON and see which cases regressed. Each run
is a list of named cases scored between 0 and 1, so the diff is just per-case
score movement against a threshold you pick.

## quick start

```
go build -o evaldiff .
./evaldiff base.json new.json --threshold 0.02
```

Exit status is 1 when at least one case dropped by the threshold or more, which
makes it usable straight in CI or a shell chain.

## flags

| flag | default | meaning |
| --- | --- | --- |
| `--threshold` | `0.02` | smallest absolute score drop that counts as a regression |
| `--format` | `text` | `text` for the grouped report, `json` for machines |
| `--quiet` | `false` | print only the summary line |

Positional arguments are `base.json` then `new.json`; both are required.

## input format

```json
{
  "name": "run-2024-05-11",
  "cases": [
    {"case": "csv-quote", "score": 0.91},
    {"case": "csv-bom", "score": 0.70}
  ]
}
```

Case names must be unique inside a run. Cases that only exist in the new run
show up as `added`, cases that only exist in the base run as `removed`, and
neither counts as a regression.

## sample output

```
base: base.json
next: new.json
threshold: 0.0200

regressed (1)
  csv-quote                        0.9100 -> 0.8800 (-0.0300)

1 regressed, 0 improved, 1 unchanged, 1 added, 0 removed
```

## exit codes

| code | meaning |
| --- | --- |
| 0 | no regressions |
| 1 | one or more regressions |
| 2 | bad flags or unreadable input |

## tests

```
go test ./...
```

Clone it with `git clone https://github.com/oielo/evaldiff` when
you want to run the fixtures locally.

Thresholds compare absolute deltas: a case moving from 0.02 to 0.01 counts as a
0.01 drop, same as any other.
