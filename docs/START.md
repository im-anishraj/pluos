# PLUOS 0.2 · Native quickstart

Extract the release archive and open a terminal in its directory. Use `./pluos` on Linux or macOS and `.\pluos.exe` in Windows PowerShell. You can also put the directory on PATH.

## No installation needed

The included power meter uses a PLUOS library with a transitive dependency. It prints `180 W` from the sample input. The executable already contains both libraries and the runtime.

```sh
./power --input readings.json
./pluos new greeting
./pluos check greeting --locked
./pluos test greeting
./pluos run greeting
./pluos add powercalc-0.1.0.plupkg --project greeting
./pluos deps --project greeting
```

Change `greeting/main.plu` to this program.

```pluos
use "pkg:powercalc"

fn main() -> Result[Unit] uses io {
    let rows = read()? |> decode[List[powercalc.Reading]]()?
    rows |> powercalc.total() |> print()
    return ok(unit)
}
```

Run `./pluos run greeting --input readings.json` to reproduce the packaged demo.

## Create a native executable

With [Go 1.24 or later](https://go.dev/dl/) on PATH, run `./pluos build greeting --locked -o meter`. The resulting `meter` or `meter.exe` runs on the same operating system and architecture without PLUOS, Go or Python installed.

Read the [native CLI guide](https://github.com/im-anishraj/pluos/blob/main/docs/native.md) and [package guide](https://github.com/im-anishraj/pluos/blob/main/docs/packages.md) for more examples and limits.
