# temptable

Small Go CLI that prints a Celsius-to-Fahrenheit table for a chosen range and step. It also accepts an optional HTTP source when readings are served as JSON.

## What it does

- Converts each Celsius value with `(c * 9/5) + 32`.
- Supports integer or decimal values for `--from`, `--to`, and `--step`.
- Rejects a step of zero or less, and ranges where `--from` is greater than `--to`.
- Caps one run at 10000 generated rows so a typo cannot flood the terminal.
- Keeps output in two aligned columns with a fixed header.

## Usage

```sh
go run . --from 0 --to 100 --step 10
```

Sample output:

```text
Celsius  Fahrenheit
-------  ----------
      0          32
     10          50
     20          68
```

For an installable binary:

```sh
go install github.com/cflpn/temptable@latest
```

## Optional HTTP source

Pass `--source` to append readings from a JSON endpoint:

```sh
go run . --source http://127.0.0.1:8080/readings
```

The endpoint returns a JSON object with a `readings` array. Each item has a `celsius` number; extra fields are ignored.

Remote values are appended after the generated table. They are not deduplicated. The client times out after 5 seconds and reads at most 1 MiB.

## Tests

```sh
go test ./...
```

The tests cover conversion, row building, range limits, formatting, and the HTTP client error paths.
