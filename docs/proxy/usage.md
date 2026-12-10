# Getting started

## Intended uses

The proxy is published as a Linux binary which is expected to be executed on a command line. It's configured by a YAML file.

## Downloading the binary

(This part is redacted because it would reveal login policies, etc)

## Running the binary

The syntax for starting the binary is:

```console
$ ./yhp-proxy-vX.Y.Z-linux_amd64 /path/to/proxy.yaml
```

## Verifying the current version

The binary accepts a `version` argument, which will cause it to print the current version semver to stdout and exit:

```console
$ ./yhp-proxy-v1.0.1-linux_amd64 version
v1.0.1
```

## Ports

By default, the proxy will run an HTTP server on port `4000`, and an additional healthcheck server on port `4001`.

These ports can be specified with environment variables (`PORT` and `HEALTHCHECK_PORT`, respectively) or via the `proxy.yaml`:

```yaml title="proxy.yaml"
server:
  port: 8001
  healthcheck_port: 8002
```

## Logs

Logs are written to stdout and stderr. There are several levels of log verbosity:

| Verbosity          | Description                              | Streams                     |
| ------------------ | ---------------------------------------- | --------------------------- |
| `silent` (default) | No logs                                  | none                        |
| `error`            | Critical errors only                     | `stderr` (errors); `stdout` |
| `info`             | General information                      | `stdout`                    |
| `warning`          | Non-critical warnings                    | `stdout`                    |
| `trace`            | Everything, including developer messages | `stdout`                    |

The level of verbosity for the proxy can be specified with an env variable (`LOG_VERBOSITY`) or via the proxy.yaml:

```yaml title="proxy.yaml"
logs:
  verbosity: error # alternatively: silent, info, warning or trace
```
