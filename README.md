# temptable

Small Go CLI for printing a Celsius to Fahrenheit table. I use it for quick sanity checks when scanning temperature values from logs.

## Behavior

- Accepts `--from`, `--to`, and `--step`; defaults are `0`, `100`, and `10`.
- The end value is inclusive.
- Step must be positive; zero or negative values exit with status 1.
- A start greater than the end is rejected.
- Ranges are capped at 10,000 rows to avoid accidental huge output.
- Output is plain text with a fixed header and one row per Celsius value.

## Usage

```sh
go run . --from 0 --to 100 --step 10
```

```text
Celsius  Fahrenheit
-------  ----------
      0        32.0
     10        50.0
     20        68.0
```

## Caveats

- Celsius values are integers; the Fahrenheit value is printed to one decimal place.
- The table is not paginated. Redirect to a file or pipe through `less` for long ranges.
- Error messages go to stderr and use non-zero exit codes.

## Tests

```sh
go test ./...
```
