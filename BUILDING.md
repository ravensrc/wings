# Building RavenSRC Wings

Use a Linux checkout with Git and Go. Check [go.mod](go.mod) for the minimum Go version and the requested toolchain. Race tests need cgo and a C compiler on a supported host. Docker Engine and a separate Panel node are needed for runtime tests.

## Compile

From the repository root:

```sh
go version
go mod download
go mod verify
CGO_ENABLED=0 go build -trimpath -o ./wings .
./wings --help
```

The local build targets the current machine. The [release workflow](.github/workflows/release.yaml) builds Linux amd64 and arm64 binaries and injects the release version.

## Check a change

```sh
go vet ./...
go test ./...
go test -race ./...
```

Run `make lint` with Make and the golangci-lint version from the [lint workflow](.github/workflows/lint.yaml). Keep the cgo override limited to the compile command.

## Test a node

Use a disposable Linux machine with Docker and a test node registered in Panel. The daemon controls the Docker socket. Keep the generated YAML readable only by the service account. Stop any other Wings process on this test host before starting a foreground run.

```sh
sudo ./wings --config /etc/ravensrc/config.yml
```

Check the node in Panel, start a disposable server on a free allocation, inspect its console, read a test file over SFTP and stop the server. Press Ctrl+C to exit the foreground process. Include the checks you ran in your [pull request](CONTRIBUTING.md).
