# AMD64 management-common with Bazel

This build compiles this checkout's CVL and translib Go code and generates its
YANG bindings, validation schemas, and install trees. It targets native AMD64
Debian Trixie with Bazel 8.5.1, Go 1.26.0, the shared SONiC GCC toolchain and
Python 3.13. It does not generate Debian packages.

| Consumer interface | Output |
| --- | --- |
| `//cvl`, `//translib`, `//translib/ocbinds` | Source-owned Go library providers, including generated bindings |
| `//dist:runtime` | Reproducible TAR: `/usr/models/yang`, `/usr/sbin/schema`, `/usr/sbin/cvl_cfg.json` |
| `//dist:codegen` | Reproducible TAR of prepared YANG, generated Go bindings, the native Redis adapter, and tree/HTML documentation for build consumers |
| `//translib/ocbinds:generated_bindings` | Generated `ocbinds.go`, outside the source tree |

The native Redis adapter and `libswsscommon` come from the same pinned
`sonic-swss-common` owner. Bazel prepares `redisconn/dial.go` from that owner's
public Go provider in its output tree and includes it in the code-generation
TAR. It does not require an installed SDK or a sibling source checkout. Make
continues to prepare the adapter from the installed SDK.

The runtime and code-generation TAR tests compare all installed files against
the existing `debian/*.install` contracts, including their bytes and archive
metadata. All payloads are root-owned with fixed timestamps and normalized
permissions. Downstream management-framework and gNMI should depend on these
owner targets and use the runtime TAR in their container composition.

## Build and test

The committed `.bazelrc` uses the maintained SONiC `main` registry and BCR.
The OpenConfig linter from
[registry PR #163](https://github.com/securely1g/sonic-bazel-registry/pull/163),
the shared goyang owner from
[registry PR #212](https://github.com/securely1g/sonic-bazel-registry/pull/212),
and the shared ygot owner from
[registry PR #214](https://github.com/securely1g/sonic-bazel-registry/pull/214)
are published there. Run these commands directly with standard `bazel`:

```sh
bazel build //cvl //translib //dist:runtime //dist:codegen
bazel test //cvl:cvl_test //translib:translib_test //translib/db:db_test \
  //translib/cs:cs_test //translib/path:path_test //translib/platform:platform_test \
  //translib/internal/apis:apis_test //translib/ocbinds:ocbinds_test \
  //translib/transformer:transformer_test \
  //dist:runtime_test //dist:codegen_contract_test //dist:schema_lint_test \
  //dist:bindings_repro_test
bazel test --config=xfmr //translib/transformer:transformer_model_test
```

Local builds and CI use the same maintained `main` registry and BCR endpoints.
CI copies the committed configuration together with its configured cache paths;
it does not replace the registry with a review snapshot.

`--config=xfmr` selects the existing transformer's `xfmrtest` Go tags and
`INCLUDE_TEST_MODELS=y` schema inputs together. Default builds do not contain
these test models. The default transformer suite uses the existing `testapp`
tests. Experimental prune tag variants are outside this initial configuration.

The native authentication tests exercise CVL and both translib client factories:

```sh
bazel test //cvl/internal/util:util_auth_test //translib/db:db_auth_test
bazel test --@io_bazel_rules_go//go/config:race=true //cvl/internal/util:util_auth_test //translib/db:db_auth_test
```

These tests require root in an isolated Docker container because they create
fixed authentication runtime files. The fixture refuses to replace an existing
`/run/redis-auth` directory. Both targets run exclusively so their policy changes
cannot interfere with other Redis suites.

Tests start private Redis instances with isolated sockets, ports, data and
configuration. The declared Redis and libyang runtime uses its matching Trixie
loader; tests never stop or modify a worker's Redis service. Existing CVL
assertions run against the same generated YIN and JSON fixtures used by Make.
The other Redis suites reuse `tools/test/dbinit.py` and `platform.json`.

## Sources and locks

Model import policy comes from `models/yang/sonic/import.mk`. The shared
`sonic-yang-models` owner builds its wheel; management-common consumes its CVL
models and applies the existing `import_yang.py` transformations. The existing
patched ygot generator produces Go bindings, and the existing owner pyang tools
produce lint results and documentation. No action clones dependencies or
mutates `vendor`, `go.mod`, or a generated source file in the checkout.

Go inputs remain pinned by `go.mod`/`go.sum`. Reusable goyang and ygot sources,
SONiC patches and dependency tests now belong to `openconfig_goyang` and
`openconfig_ygot`; this repository consumes their public targets. Gazelle reads the source module directly.
A consuming module can select a newer compatible Go dependency through its own
`go.mod`. CI records the selected versions for review.

The native owner requires the Trixie host platform for its schema-generation
tools, as configured in `.bazelrc`. The owner and consumer roots initialize the
native owner's Rust extension without an SDK because these targets compile only
Go and C/C++.

Python tool dependencies are pinned with hashes in `requirements_lock.txt`.
`tools/test/apt.lock.json` freezes the AMD64 Redis 8.0.2 test runtime and its
40-package dependency closure by source URL and SHA256. These external Debian
packages are imported, not produced. To refresh the test lock, resolve only
`mgmt_test_deps` through the selected rules_distroless `apt.install` using the
same immutable Trixie snapshots, export that set's generated lock content, and
rerun all private-Redis suites. Do not replace it with live host packages.

`MODULE.bazel.lock` is generated, ignored, and retained as CI evidence. Bazel's
local action and repository caches can be reused; no clean is needed between
edits. CI starts from a source checkout without generated files and records
the selected inputs, exact TAR hashes, native architecture, commit parents,
test logs, and schema-edit timings in its downloadable artifact.

Run `python3 tools/bazel/check_incremental.py` to measure a normal build, a
no-op, a schema-node edit, and restoration. It verifies that the runtime TAR,
code-generation TAR and Go bindings change after the edit and return to their
original SHA256 values after restoration. Source bytes are restored even when
validation fails. `BAZEL_COMMAND` and `BAZEL_BUILD_FLAGS` accept local cache
configuration; their use does not change the checked-in build contract.

## Consuming the public Go libraries

The consuming root selects Go 1.26.0, Python 3.13 and the public goyang/ygot
owners. Their Go import paths resolve to one shared type graph; downstream roots
do not copy their patches. Gazelle permits the remaining unrelated dependency
overrides only in the root module: those existing jsonquery/xmlquery/xpath/glog
settings remain explicit in the consumer. See [the checked consumer module](tests/consumer/MODULE.bazel)
and its [Go replacements](tests/consumer/go.mod). It compiles against the public
CVL, translib and generated bindings without copying their source. In particular,
retain the pinned glog replacement required by the existing glog patch.

CI also builds this separate consumer workspace with `--override_module` pointing
to the tested source checkout. Registry validation replaces that local override
with the immutable source registration. The consumer-root configuration is not
an isolated second copy of the owner's Go dependency graph.

The inherited patched YANG generator used map iteration for ordered child lists,
identity inheritance, cross-module augments, and union enum reflection candidates. The shared goyang owner keeps YANG declaration order and makes unordered
traversals stable. The shared ygot owner follows stored union subtype indexes,
preserving the declared hardware-before-software precedence. The binding
reproducibility test runs the actual generator in 20 independent processes and
compares all output bytes, so restoring an action-cache entry cannot mask a
nondeterministic generator.

CI copies the setup action's disk and repository cache settings alongside the
committed registry configuration. The owner and consumer keep separate output
bases, so validating the consumer preserves the owner's retained test results.

The ygot owner also carries explicitly documented compatibility corrections found
by its complete original test suite, including incompatible-assignment errors,
binary/container validation, destination-map preservation and annotation handling.
It retains SONiC's deliberate compact JSON output without implicit validation.
Those source changes are described by registry #214; legacy Make uses its existing
vendor patches until separately updated.

[Registry #212](https://github.com/securely1g/sonic-bazel-registry/pull/212)
published the selected goyang owner on `main`, and
[registry #214](https://github.com/securely1g/sonic-bazel-registry/pull/214)
published the selected ygot owner on `main`. Both modules are consumed directly
from the maintained registry.

## Merge queue CI

`.github/workflows/merge-queue.yml` reuses `bazel.yml`
on `merge_group` events for `master`. The stable `Bazel merge queue`
check passes immediately on PRs, so the existing PR Bazel checks remain
optional. On queue commits it requires every reused Bazel workflow to succeed;
failure, cancellation, skipped jobs or missing results do not pass.
The existing Bazel targets, architecture coverage and artifacts are retained.

After merging this change, a repository administrator must:

1. Keep **all existing required PR checks and their app bindings**. Add
   `Bazel merge queue` with GitHub Actions as its source; do not require the
   individual optional PR Bazel jobs instead.
2. Enable **Require merge queue** for `master` in the same branch protection
   or ruleset. Choose a status-check timeout of **120 minutes**, allowing
   time for Bazel execution and runner startup.
3. Ensure Azure uses the YAML CI trigger for
   `gh-readonly-queue/master/*`. On those refs Azure acknowledges the queue
   without running the legacy builds/tests. Ordinary PR and branch validation
   is unchanged.

Approve EasyCLA's merge-queue read permission if the installed GitHub App has
a pending permission request. See the
[EasyCLA merge queue guide](https://docs.linuxfoundation.org/lfx/easycla/v2-current/configuring-merge-queue-on-github-for-branch-protection).

Apply these settings in the existing `master` rulesets, which already require
Azure and EasyCLA, even though legacy branch protection is not configured.

Before broad rollout, enqueue a small PR and confirm Bazel validates the combined
merge-group SHA, the existing required acknowledgements report non-failing
results, and legacy test/scan jobs do not execute on the queue ref. This PR
does not change repository settings or deploy/update any external app.
