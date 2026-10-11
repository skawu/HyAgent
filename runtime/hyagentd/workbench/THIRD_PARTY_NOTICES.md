# Third-party notices - HyAgent P0A-08 Workbench (draft for Issue #92)

Generated on 2026-10-11T13:29:17.108Z from the shipped binaries and the resolved dependency tree.
Source of the module list: `go version -m "HyAgent Workbench.exe"` and `go version -m hyagentd.exe`.
Source of licence values: each component's own LICENSE / package.json file (path recorded per row in `third_party_licenses.csv`).
Components whose licence could not be read from a real file are listed under UNKNOWN and were NOT guessed.

Provenance locators in `third_party_licenses.csv` and `sbom.spdx.json` are
portable: `%GOMODCACHE%\\...` is relative to the Go module cache and
`%FRONTEND_NODE_MODULES%\\...` to the workbench's resolved frontend
node_modules directory. They identify source files previously examined in the
Windows build environment without disclosing developer-specific file-system
locations. These locators do NOT mean licence text has been shipped with the
installer; required release notices, copies and redistribution terms remain
subject to Issue #92 review.

## Apache-2.0

- github.com/openai/openai-go v1.12.0
- github.com/tkrajina/go-reflector v0.5.8
- google.golang.org/genproto/googleapis/rpc v0.0.0-20260706201446-f0a921348800
- google.golang.org/grpc v1.84.0
- typescript 5.8.3

## BSD-2-Clause

- entities 4.5.0
- github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c
- github.com/pkg/errors v0.9.1

## BSD-3-Clause

- github.com/google/uuid v1.6.0
- github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec
- golang.org/x/net v0.57.0
- golang.org/x/sys v0.47.0
- golang.org/x/text v0.40.0
- google.golang.org/protobuf v1.36.12
- modernc.org/libc v1.75.7
- modernc.org/mathutil v1.7.1
- modernc.org/memory v1.12.1
- modernc.org/sqlite v1.59.0
- normalize-wheel-es 1.2.0
- source-map-js 1.2.2
- speakingurl 14.0.1

## ISC

- minimatch 9.0.9
- picocolors 1.1.1

## MIT

- @babel/helper-string-parser 7.29.7
- @babel/helper-validator-identifier 7.29.7
- @babel/parser 7.29.9
- @babel/types 7.29.8
- @ctrl/tinycolor 3.6.1
- @element-plus/icons-vue 2.3.2
- @esbuild/win32-x64 0.25.12
- @floating-ui/core 1.8.0
- @floating-ui/dom 1.8.0
- @floating-ui/utils 0.2.12
- @jridgewell/sourcemap-codec 1.6.0
- @popperjs/core 2.11.8
- @rollup/rollup-win32-x64-gnu 4.64.4
- @rollup/rollup-win32-x64-msvc 4.64.4
- @types/estree 1.0.9
- @types/lodash 4.17.26
- @types/lodash-es 4.17.12
- @types/web-bluetooth 0.0.16
- @vitejs/plugin-vue 5.2.4
- @volar/language-core 2.4.15
- @volar/source-map 2.4.15
- @volar/typescript 2.4.15
- @vue/compiler-core 3.5.18
- @vue/compiler-dom 3.5.18
- @vue/compiler-sfc 3.5.18
- @vue/compiler-ssr 3.5.18
- @vue/compiler-vue2 2.7.16
- @vue/devtools-api 7.7.10
- @vue/devtools-kit 7.7.10
- @vue/devtools-shared 7.7.10
- @vue/language-core 2.2.12
- @vue/reactivity 3.5.18
- @vue/runtime-core 3.5.18
- @vue/runtime-dom 3.5.18
- @vue/server-renderer 3.5.18
- @vue/shared 3.5.18
- @vueuse/core 9.13.0
- @vueuse/core/node_modules/vue-demi 0.14.10
- @vueuse/metadata 9.13.0
- @vueuse/shared 9.13.0
- @vueuse/shared/node_modules/vue-demi 0.14.10
- alien-signals 1.0.13
- async-validator 4.2.5
- balanced-match 1.0.2
- birpc 2.9.0
- brace-expansion 2.1.7
- copy-anything 4.1.5
- csstype 3.2.3
- dayjs 1.11.23
- de-indent 1.0.2
- element-plus 2.10.4
- esbuild 0.25.12
- escape-html 1.0.3
- estree-walker 2.0.2
- fdir 6.5.0
- git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3
- github.com/bep/debounce v1.2.1
- github.com/dustin/go-humanize v1.0.1
- github.com/go-ole/go-ole v1.3.0
- github.com/leaanthony/go-ansi-parser v1.6.1
- github.com/leaanthony/slicer v1.6.0
- github.com/leaanthony/u v1.1.1
- github.com/mattn/go-isatty v0.0.24
- github.com/ncruces/go-strftime v1.0.0
- github.com/rivo/uniseg v0.4.7
- github.com/samber/lo v1.49.1
- github.com/tidwall/gjson v1.14.4
- github.com/tidwall/match v1.1.1
- github.com/tidwall/pretty v1.2.1
- github.com/tidwall/sjson v1.2.5
- github.com/wailsapp/go-webview2 v1.0.22
- github.com/wailsapp/mimetype v1.4.1
- github.com/wailsapp/wails/v2 v2.16.0
- he 1.2.0
- hookable 5.5.3
- lodash 4.18.1
- lodash-es 4.18.1
- lodash-unified 1.0.3
- magic-string 0.30.21
- memoize-one 6.0.0
- mitt 3.0.1
- muggle-string 0.4.1
- nanoid 3.3.20
- path-browserify 1.0.1
- perfect-debounce 1.0.0
- picomatch 4.0.7
- pinia 3.0.3
- postcss 8.5.29
- rfdc 1.4.1
- rollup 4.64.4
- superjson 2.2.6
- tinyglobby 0.2.17
- vite 6.3.5
- vscode-uri 3.2.0
- vue 3.5.18
- vue-router 4.5.1
- vue-router/node_modules/@vue/devtools-api 6.6.4
- vue-tsc 2.2.12

This document is evidence for Issue #92 review. It is not itself a legal conclusion, and it does not
replace the release gate: no obligation is discharged by generating it.
