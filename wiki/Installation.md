# Installation

## Prerequisites

- Go 1.27.1 or higher for source builds.
- `make` (optional, to build from source).
- A CGO-enabled toolchain (GCC or Clang) for source builds. The embedded vector database requires C and C++ bindings.
- Linux for commands that open the embedded store.

## Install Pre-built Binaries (Recommended)

1. Download the pre-built Linux binary from the [GitHub Releases](https://github.com/nmdra/notebrain-cli/releases) page.
2. Extract the archive.
3. Put the `notebrain` binary in your `$PATH`.

NoteBrain ships for Linux amd64. Store commands require shared file locking. Builds on platforms without a supported lock implementation cannot open the embedded store.

## Build from Source

1. Clone the repository:
   ```bash
   git clone https://github.com/nmdra/notebrain-cli.git
   cd notebrain-cli
   ```

2. Use Make to build the binary:
   ```bash
   make build
   ```
   Note: This command executes `CGO_ENABLED=1 go build -o notebrain .`

3. Move the binary to a directory in your `$PATH`:
   ```bash
   sudo mv notebrain /usr/local/bin/
   ```

## Configuration

NoteBrain uses a TOML file for persistent configuration. The default location is `~/.notebrain/config/config.toml`.

1. Create the configuration directory:
   ```bash
   mkdir -p ~/.notebrain/config
   ```

2. Copy the template from the repository:
   ```bash
   cp config.example.toml ~/.notebrain/config/config.toml
   ```

3. Edit `~/.notebrain/config/config.toml`. Set your vault path, the database storage location, and the default format:
   ```toml
   vault-path = "/path/to/your/Obsidian Vault"
   vault-name = "My Vault"
   chroma-path = "~/.notebrain/chroma"
   format = "text"
   ```

By default, NoteBrain stores the local ChromaDB database at `~/.notebrain/chroma`. You can override any setting with command-line flags (for example, `--chroma-path`, `--vault-path`, `--format`).

## Chroma Runtime Setup and Recovery

Store commands require the local Chroma runtime library. Normal commands check that the library is available before opening the database. They do not download it automatically.

For first-time setup, or after a dependency upgrade, explicitly allow the runtime download:

```bash
NOTEBRAIN_ALLOW_RUNTIME_DOWNLOAD=1 notebrain stats --format=json
```

This command downloads and verifies the runtime for the version used by the binary. It can take several minutes. Let it finish before running other store commands. After setup, omit the environment variable.

The runtime cache is separate from your indexed data:

```text
~/.cache/chroma/local_shim/<version>/<platform>/
```

If the reported `.download.lock` exists, read the process ID stored in that file and check whether the process is running. Wait if it is running. Otherwise, confirm that no runtime download is active, then remove only that lock file. Run the setup command again. Do not delete the database or use a library from a different runtime version.

You can supply an existing compatible runtime with `CHROMA_LIB_PATH=/absolute/path/to/libchroma_shim.so`. NoteBrain checks that this file is readable and non-empty before opening the store.

## Connect an MCP Client

Use an installed binary that supports `notebrain mcp serve`. After Chroma runtime setup and `notebrain ingest`, follow the [MCP setup guide](MCP.md). The MCP client must run as the same user as the ingestion job if they share a store. If the client uses a different `PATH` or home directory, set an absolute binary path and supply the correct `--config` and `--chroma-path` as startup arguments.

MCP does not install runtime or model files. Run setup and recovery with the regular CLI.

## ONNX Model Recovery

Semantic commands use the local `all-MiniLM-L6-v2` model. The model cache is:

```text
~/.cache/chroma/onnx_models/all-MiniLM-L6-v2/onnx/
```

The cache must contain these non-empty files:

```text
model.onnx
tokenizer.json
```

Run the diagnostic command before you run a semantic command:

```bash
notebrain doctor
```

If the model is missing, let NoteBrain download and verify the pinned Chroma archive:

```bash
notebrain doctor --fix
```

`doctor` does not download the model unless you pass `--fix`. Repair requires network access and can take several minutes. It verifies the archive's SHA-256 checksum before it installs missing or empty model files, preserves existing readable non-empty model files, and checks model availability again. It does not reset or delete the ChromaDB database, repair database corruption, or remove existing download locks. If the download fails, fix the reported network or file-permission issue and run the command again.

After doctor passes, retry `notebrain ingest` or your semantic command.

For manual recovery, download and verify the pinned Chroma archive:

```bash
archive=/tmp/notebrain-onnx.tar.gz
url=https://chroma-onnx-models.s3.amazonaws.com/all-MiniLM-L6-v2/onnx.tar.gz
curl -fL "$url" -o "$archive"
printf '%s  %s\n' \
  913d7300ceae3b2dbc2c50d1de4baacab4be7b9380491c27fab7418616a16ec3 \
  "$archive" | sha256sum -c -
model_dir=~/.cache/chroma/onnx_models/all-MiniLM-L6-v2/onnx
mkdir -p "$model_dir"
tar -xzf "$archive" -C "$model_dir"
notebrain doctor
```

The archive URL and checksum are in `vendor/github.com/amikos-tech/chroma-go/pkg/embeddings/default_ef/download_utils.go`.

If NoteBrain reports an active download lock, wait for the process to finish. Do not remove the lock.

If NoteBrain reports a stale lock, confirm that the reported process ID is not running. Then remove only the lock file and run `notebrain doctor` again:

```bash
rm ~/.cache/chroma/onnx_models/.download.lock
notebrain doctor --fix
```

Do not remove the ChromaDB directory. The lock file and model cache are separate from the indexed vault data.

## ONNX Runtime Recovery

Semantic commands load a shared ONNX Runtime library. NoteBrain downloads the pinned library from PyPI and caches it at:

```text
~/.cache/notebrain/onnxruntime/libonnxruntime.so.1.23.1
```

If the download fails, install ONNX Runtime yourself (`pip install onnxruntime`) and point NoteBrain at the library:

```bash
export CHROMAGO_ONNX_RUNTIME_PATH=/path/to/libonnxruntime.so
```

NoteBrain uses the path from `CHROMAGO_ONNX_RUNTIME_PATH` (or `ONNXRUNTIME_LIB_PATH`) when it is set. Delete the cached file to force a fresh download.
