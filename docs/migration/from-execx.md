# Migrate from Execx

Process continues Execx under the module path `github.com/goforj/process`. It requires Go 1.27 or newer, the same minimum as Execx v1.2.

We renamed Execx to Process because the name describes the library's responsibility: running commands and managing subprocesses. Process tells users what the package is and what it does more clearly than Execx.

## Update an application

Install Process:

```sh
go get github.com/goforj/process
```

Change each import from `github.com/goforj/execx` to `github.com/goforj/process`. Change the corresponding package qualifier from `execx` to `process`.

```go
output, err := process.Command("echo", "hello").OutputTrimmed()
if err != nil {
	return err
}
fmt.Println(output)
// hello
```

The command, pipeline, streaming, decoding, cancellation, and process-lifecycle APIs retain their behavior. Diagnostic messages and the default shadow-print prefix use `process`.

## Migrate shared types together

Process defines its own types. `process.Result` and `execx.Result` are distinct, as are their command, decoder, and callback types. Update code on both sides of an API that exchanges those values. Applications can depend on both libraries while migrating, but cannot assign their named types interchangeably.

## Existing Execx dependencies

The Execx repository, module path, package name, and existing tags remain available. Its final v1.2.2 release includes a module deprecation notice and migration link. Existing dependency pins and `github.com/goforj/execx@latest` continue to resolve to Execx.

Future development happens in Process. Execx remains a frozen legacy repository. Process's own module versions start at v0.1.0.

Process preserves Execx's commit history and [earlier releases](https://github.com/goforj/process/releases). Historical Execx tags use the `execx/v...` prefix, point to the original commits, and retain the Execx module path. The original source is available under the MIT license at [Execx commit 818d172](https://github.com/goforj/execx/tree/818d172e18cd1ae21f6980d7ea845d366d04a479).
