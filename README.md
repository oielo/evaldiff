# evaldiff

Compare two eval runs exported as JSON and see which cases regressed.

```
go build -o evaldiff .
./evaldiff base.json new.json --threshold 0.02
```
