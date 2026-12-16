# Packages in PLUOS 0.2

A project has a `pluos.json` manifest and a `pluos.lock` file. Applications start in `main.plu`. Libraries start in `lib.plu`. `pluos new` creates the manifest, lockfile and entry file.

## Build an app with a local library

From an empty directory, run the following commands.

```sh
pluos new maths --lib
pluos new calculator
pluos test maths
pluos add ./maths --project calculator
pluos deps --project calculator
```

Replace `calculator/main.plu` with this program.

```pluos
use "pkg:maths"

fn main() uses io {
    print(maths.double(21))
}

test "composes a library call" {
    assert(10 |> maths.double() == 20)
}
```

```sh
pluos install --project calculator --offline
pluos check calculator --locked
pluos test calculator --locked
pluos run calculator --locked
pluos build calculator --locked -o calculator-app
```

The CLI and the compiled application print `42`. The generated calculator manifest looks like this.

```json
{
  "name": "calculator",
  "version": "0.1.0",
  "kind": "app",
  "dependencies": {
    "maths": {
      "version": "0.1.0",
      "path": "../maths"
    }
  }
}
```

Source arguments to `add` resolve from your working directory. Stored paths are relative to the manifest and use forward slashes. Move local projects together or switch to a package bundle. Package commands default to the current directory and accept `--project DIR`.

## Export and share a library

```sh
pluos pack --project maths -o maths-0.1.0.plupkg
pluos add ./maths-0.1.0.plupkg --project calculator
pluos run calculator --locked
```

A `.plupkg` is a versioned JSON source bundle. It contains the library's reachable PLUOS source and its transitive dependencies, sorted deterministically. Its maximum size is 16 MiB. The loader resolves bundled imports in memory. It never needs to extract the source or execute installation scripts. Keep the local bundle available at its manifest path.

For a published bundle, use its direct HTTPS download URL. An optional `--sha256 HEX` checks a known digest before accepting the bundle. Without this flag the first download establishes the pin. Confirm the source before doing that. URL credentials, query strings and fragments are unsupported.

```sh
pluos add https://github.com/im-anishraj/pluos/releases/download/v0.2.0/powercalc-0.1.0.plupkg --project calculator
pluos install --project calculator
pluos deps --project calculator
```

The remote archive is cached under `vendor/SHA256.plupkg` inside its project. Commit the manifest and lockfile. A fresh checkout can restore missing remote archives with `pluos install`. Pass `--offline` to require an existing cache. `check`, `run`, `test` and `build` never download packages.

## Versions and imports

- Names start with a lowercase ASCII letter, contain at most 64 lowercase letters, digits or underscores, and cannot be reserved words or built-ins. Versions use three decimal components, for example `1.4.0`. Dependency versions are exact.
- `use "pkg:maths"` exposes a direct dependency through its package name. Call `maths.double(21)` or name a record type such as `powercalc.Reading`. Record and function names may repeat across libraries. Package declarations are public. Imports are shared within a package.
- `use "part.plu"` loads another file inside the current package. Only direct dependencies may be imported. Dependencies may have their own direct dependencies. Cycles and conflicting packages with the same name fail resolution.
- `pluos test` runs tests in the selected project. To test a dependency, run its own tests. Dependency test blocks are excluded from the consuming program.

## Locking and upgrades

`pluos.lock` records direct references and the exact version, SHA-256 content digest and requirements of each resolved library. Hashes cover reachable source including comments, with UTF-8 BOM removal and CRLF normalization. The application may change without refreshing its dependency lock.

| Situation | Command |
| --- | --- |
| Review direct and transitive pins | `pluos deps` |
| Accept reviewed changes to a local library's source | `pluos lock` |
| Upgrade a version or replace a bundle | Run `pluos add PATH_OR_URL` again and inspect the manifest and lock diff |
| Remove a dependency | Delete its imports and calls, then run `pluos remove NAME` |
| Verify an offline checkout | `pluos install --offline` followed by `pluos test --locked` |

Adding and removing dependencies refreshes the full lock. Review all changed pins. A stale lock stops normal project commands. Use `pluos lock` after a manual manifest edit. There is no central registry or automatic version-range selection in this release.

See [the package application](../examples/packages/main.plu), [powercalc](../examples/libraries/powercalc/lib.plu) and [units](../examples/libraries/units/lib.plu) for a complete three-package example.
