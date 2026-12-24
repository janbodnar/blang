# blang  

blang compiles B, the language Ken Thompson developed at Bell Labs around  
1969 that preceded C. It accompanies a series of B articles and tutorials.  
The compiler runs locally as a command-line tool or in a browser playground.  

## Build and run  

Install Go 1.22 or later. The compiler uses the Go standard library.  

```sh  
git clone https://github.com/janbodnar/blang.git  
cd blang  
go build ./cmd/blang  
```  

On Windows, run `go build -o blang.exe ./cmd/blang` and use `.\blang.exe`  
in PowerShell. To install into Go's binary directory, run  
`go install ./cmd/blang` from the repository.  

Save this Thompson B program as `hello.b`.  

```b  
main() {  
    extrn putchar;  
    putchar('He');  
    putchar('ll');  
    putchar('o,');  
    putchar(' B');  
    putchar('!*n');  
}  
```  

```sh  
./blang run hello.b  
```  

The program prints `Hello, B!` and a newline. A character constant can  
pack multiple characters into one word. Here `*n` is the newline escape.  

## CLI commands  

| Command | Result |  
| --- | --- |  
| `run` | Compile and execute a source file. |  
| `dis` | Compile and print source-positioned bytecode. |  
| `tokens` | Print tokens and positions as tab-separated rows. |  
| `ast` | Print the parsed syntax tree as JSON. |  

Put options after the command and before the source filename. All commands  
accept `--profile=thompson` or `--profile=johnson`.  

```sh  
./blang dis hello.b  
./blang tokens hello.b  
./blang ast hello.b  
./blang run --profile=johnson --max-steps=1000000 testdata/johnson/EX-K-008.b  
printf 'abc' | ./blang run --profile=johnson testdata/johnson/J11-copy.b  
```  

B reads program input from stdin and writes output to stdout. Warnings and  
errors go to stderr. Exit status is 0 for normal completion, 1 for a  
compiler, runtime or I/O error, and 2 for invalid command usage. The B  
entry return word is available through the Go and browser APIs.  

## B profiles and compatibility  

| Profile | Word | Packed character | Local vector example | Condition `1 & 2` |  
| --- | --- | --- | --- | --- |  
| Thompson (default) | 16 bits | Two 8-bit slots | `auto v 10;` has 10 elements | False, using bitwise AND |  
| Johnson | 36 bits | Four 9-bit slots | `auto v[10];` has 11 elements | True, using truth-context AND |  

Thompson follows the PDP-11 reference. Johnson follows the MH-TSS  
reference. Johnson also has `break`, `default`, and a first-use rule for  
implicit external calls. Kernighan's tutorial supplies Johnson examples.  
[Manuals and source provenance](docs/sources/README.md)  

B uses a single machine-word representation for integers, addresses and  
callable values. Declarations such as `auto n;` and `extrn putchar;`  
describe storage or linkage. C added typed declarations and pointers,  
structures, and a distinct character type. B also spells compound  
assignment as `=+` and uses `*n` for a newline escape.  

Both profiles supply `char`, `lchar`, `getchar`, `putchar`, `printf` and  
`exit`. Johnson adds `getvec` and `rlsevec`. This is a selected runtime  
subset. Historical file units, operating system calls and foreign-language  
interfaces are outside its scope.  
[Historical runtime exclusions](COMPATIBILITY.md#excluded-historical-runtime-facilities)  

## VM and departures  

The compiler resolves names and lays out static storage before emitting  
stack bytecode. The Go VM uses word-addressed memory for arguments, local  
variables and vectors, and an operand stack for expression evaluation.  
Checked code tokens identify functions and labels. Thompson's historical  
threaded code dispatched through addresses of interpreter routines. This  
VM dispatches portable opcodes in Go. The Johnson profile uses the same  
VM design with its own word and language rules.  

Implementation policies include left-to-right evaluation where the manuals  
leave it open, zero initialization of automatic storage, checked memory and  
code targets, and distinct Johnson external names with a warning for  
historical loader collisions. `printf` supports `%d`, `%o`, `%c` and  
`%s`. Its `%%` behavior is an explicit extension.  
[Compatibility decisions](COMPATIBILITY.md) · [Conformance matrix](CONFORMANCE.md)  

## Limits and encoding  

| `blang run` option | Default |  
| --- | --- |  
| `--max-steps` | 50,000,000 work units, including dispatch and runtime work |  
| `--max-memory` | 49,152 Thompson or 262,144 Johnson words, including address zero |  
| `--max-depth` | 1,024 active user-function frames |  
| `--max-output` | 1,048,576 output bytes |  

CLI and Go callers can raise or lower the work, depth and output limits.  
Memory can be lowered within the profile cap. The parser bounds nesting  
at 512. Initialization itself consumes work. Ctrl+C requests cancellation.  
A native reader or writer that is blocked must return before execution can  
observe cancellation.  

Source is ASCII. The CLI and Go API use raw input and output bytes. At EOF  
`getchar()` returns 4, which is also the B EOT character. Output skips  
NUL and EOT, and an emitted Johnson slot above 255 raises an encoding  
error. The browser encodes input as UTF-8 bytes and decodes output as UTF-8,  
using replacement characters for invalid sequences.  

## Browser playground  

Build WebAssembly with standard Go and serve the assets over local HTTP.  
The shell script copies the matching Go support script into `web/`.  

```sh  
./build-wasm.sh  
python3 -m http.server 8000 --bind 127.0.0.1 --directory web  
```  

Open [the playground](http://127.0.0.1:8000/). Choose the Johnson hello,  
Thompson recursive `printn`, or input-copy example and click **Run**.  
The editor accepts source, input, a profile and optional lower limits.  
**Cancel** terminates the worker and discards the active request. The next  
run gets a fresh worker. A completed failure displays any partial output.  

Inside the worker, `bRun(source, input, profile, options?)` returns  
`output`, `diagnostics` (warnings), `error` (or null), `statistics` and  
`value`. The optional object accepts positive integers up to the profile  
defaults in `maxSteps`, `maxMemory`, `maxDepth` and `maxOutput`.  

## Go API  

Import `blang/b` from this module. The main entry points in package `b`  
have these signatures.  

```go  
func Compile(source Source, profile Profile, options Options) (*Executable, error)  
func Run(program *Executable, input io.Reader, output io.Writer, options Options) (Result, error)  
```  

Use `b.Source{Filename: "hello.b", Text: source}` and choose  
`b.Thompson` or `b.Johnson`. An executable can be reused with fresh VM state  
on each run. Its `Warnings()` returns diagnostics and `Disassemble(w)`  
writes bytecode. Fatal diagnostics are `*b.Diagnostic` values with a phase,  
stable code, message and, where applicable, a source position.  

`b.Options` provides `Context`, `MaxSteps`, `MaxMemory`, `MaxDepth`, and  
`MaxOutput`. Zero selects a default and a nil context uses  
`context.Background()`. Compile and Run each use the options passed to  
that call. Nil input acts as empty input and nil output discards bytes while  
still counting them. `Result` contains the return word and statistics for  
work, peak call depth, and bytes accepted by the writer. On runtime failure,  
the writer keeps accepted output and the result reports work to that point.  

## Verify  

```sh  
go test ./...  
python3 docs/check_batch1.py  
```  

The native suite includes 96 cases for 92 inventoried manual and tutorial  
entries. The full inventory records fixture adaptations and exclusions.  
The final batch report lists native and browser commands, observed outcomes  
and remaining verification gaps.  

- [Example inventory](testdata/examples.md)  
- [Requirement and test mapping](docs/requirements.md)  
- [Batch 9 verification report](batches.md#batch-9-report)  
