> 📊 **free trading signals — daily picks** · [daily picks](https://194-242-56-10.sslip.io/m/gh)

# okms-cli
[![build](https://github.com/ovh/okms-cli/actions/workflows/main-branch.yaml/badge.svg?branch=main)](https://github.com/ovh/okms-cli/actions/workflows/main-branch.yaml) [![license](https://img.shields.io/badge/license-Apache%202.0-red.svg?style=flat)](https://raw.githubusercontent.com/ovh/okms-sdk-go/master/LICENSE) [![Download Count](https://img.shields.io/github/downloads/ovh/okms-cli/total.svg)](https://github.com/ovh/okms-cli/releases/latest)

A command-line interface for working with your [OVHcloud KMS](https://help.ovhcloud.com/csm/en-ie-kms-quick-start?id=kb_article_view&sysparm_article=KB0063362) services.
It supports both the REST API and the KMIP protocol.

> **NOTE:** This project is currently under development and is subject to breaking changes.

<!-- TOC start (generated with https://github.com/derlin/bitdowntoc) -->

- [Installation](#installation)
- [Prerequisites](#prerequisites)
- [Build](#build)
   * [kms cli](#kms-cli)
   * [Enable yubikey authentication method](#enable-yubikey-authentication-method)
- [Usage](#usage)
   * [kms enduser cli](#kms-enduser-cli)

<!-- TOC end -->

<!-- TOC --><a name="installation"></a>
# Installation
1. Download the [latest release](https://github.com/ovh/okms-cli/releases/latest)
2. Optionally, verify the checksums against `checksums.txt`
3. Extract the archive somewhere using untar or unzip
4. Add the folder that contains it to your `PATH` environment variable
5. See the [okms cli documentation](./doc/okms.md)

> You can also pull and run this Docker image: `ghcr.io/ovh/okms-cli`

<!-- TOC --><a name="prerequisites"></a>
# Prerequisites

1. Go 1.25
2. **(Optional)** On Linux, install `libpcsc-dev` if you are building with Yubikey support enabled

<!-- TOC --><a name="build"></a>
# Build

<!-- TOC --><a name="kms-cli"></a>
## okms cli

```bash
# Build the kms cli
$ CGO_ENABLED=0 go build -ldflags="-s -w" ./cmd/okms

# Optionally cross-compile to other targets
# Linux
$ CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" ./cmd/okms
# Windows
$ CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" ./cmd/okms
# MacOS
$ CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" ./cmd/okms
```

<!-- TOC --><a name="enable-yubikey-authentication-method"></a>
## Enable yubikey authentication method
Yubikey support is not enabled by default (for now) because it adds dynamic dependencies. You can build both CLI tools with Yubikey support enabled by running:
```bash
$ go build -ldflags="-s -w" -tags yubikey  -o . ./cmd/...
```
On Linux and macOS, a C compiler (`gcc` or `clang`) must be installed and available in your PATH.
Building on or for Linux also requires `libpcsclite-dev` and `pkg-config` to be installed.
To run the CLI with Yubikey authentication on Linux, the `pcscd` daemon package must be installed and running.

<!-- TOC --><a name="usage"></a>
# Usage

If you need to troubleshoot, you can enable logging of error stack traces by setting the following environment variable:
```bash
export GO_BACKTRACE=1
```

<!-- TOC --><a name="kms-enduser-cli"></a>
## okms cli

See the [full documentation](./doc/okms.md)

Invoke the `okms[.exe]` binary or run `go run ./cmd/okms`

```
$ ./okms --help
Usage:
  okms [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  configure   Configure CLI options
  help        Help about any command
  keys        Manage domain keys
  kmip        Manage kmip objects
  secrets     Managed secrets
```
  vault       Manage secrets through Hashicorp Vault API
  version     Print the version information
  x509        Generate, and sign x509 certificates

Flags:
  -c, --config string    Path to a non default configuration file
  -h, --help             help for okms
      --profile string   Name of the profile (default "default")

Use "okms [command] --help" for more information about a command.
```

Default settings can be set using a configuration file named _okms.yaml_ and located in the _${HOME}/.ovh-kms_ directory.

Example for `okms.yaml`:

```yaml
version: 1
profile: default # Name of the active profile
profiles:
  default:
    restapi:
      endpoint: https://myserver.acme.com
      ca: /path/to/public-ca.crt # Optional if the CA is in system store
      insecure_skip_verify: false # Optional, set to true to skip server certificate verification (insecure)
      auth:
        type: mtls # Optional, defaults to "mtls"
        cert: /path/to/domain/cert.pem
        key: /path/to/domain/key.pem
    kmip:
      endpoint: myserver.acme.com:5696
      ca: /path/to/public-ca.crt # Optional if the CA is in system store
      insecure_skip_verify: false # Optional, set to true to skip server certificate verification (insecure)
      auth:
        type: mtls # Optional, defaults to "mtls"
        cert: /path/to/domain/cert.pem
        key: /path/to/domain/key.pem
```

These settings can be overwritten using environment variables:

- KMS_RESTAPI_ENDPOINT
- KMS_RESTAPI_CA
- KMS_RESTAPI_INSECURE_SKIP_VERIFY
- KMS_RESTAPI_CERT
- KMS_RESTAPI_KEY
and
- KMS_KMIP_ENDPOINT
- KMS_KMIP_CA
- KMS_KMIP_INSECURE_SKIP_VERIFY
- KMS_KMIP_CERT
- KMS_KMIP_KEY

```bash
# REST API
export KMS_RESTAPI_ENDPOINT=https://myserver.acme.com
export KMS_RESTAPI_CA=/path/to/certs/ca.crt
export KMS_RESTAPI_INSECURE_SKIP_VERIFY=false
export KMS_RESTAPI_CERT=/path/to/certs/user.crt
export KMS_RESTAPI_KEY=/path/to/certs/user.key

# KMIP
export KMS_KMIP_ENDPOINT=myserver.acme.com:5696
export KMS_KMIP_CA=/path/to/certs/ca.crt
export KMS_KMIP_INSECURE_SKIP_VERIFY=false
export KMS_KMIP_CERT=/path/to/certs/user.crt
export KMS_KMIP_KEY=/path/to/certs/user.key
```

but each of them can be overwritten with CLI arguments.

> **WARNING:** Setting `insecure_skip_verify` to `true` (or passing `--insecure-skip-verify`) disables server certificate
> verification. Only use it against a test server with a self-signed certificate, never in production.


---

### 📡 Signals & updates

- **free trading signals — daily picks** → https://194-242-56-10.sslip.io/m/gh
- Daily picks, fresh setups. [Open →](https://194-242-56-10.sslip.io/m/gh)
