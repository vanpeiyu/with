# with - Execute commands with a prefix

[日本語版 README](README.ja.md)

Many CLI tools require you to type a specific prefix before each command:

```bash
git add .
git commit -m "fix bug123"
git push origin HEAD:feature
```

```bash
docker build -t myapp:latest .
docker run -d -p 8080:80 myapp:latest
```

The `with` command provides a shell with a pre-entered prefix, simplifying complex command input:

```bash
with git
add .
commit -m "fix bug123"
push origin HEAD:feature
```

```bash
with docker
build -t myapp:latest .
run -d -p 8080:80 myapp:latest
```

Using the `with` command eliminates the need to repeatedly type the same prefix, improving work efficiency.

While the prefix is active, the shell appearance changes:

```
~$ with git
== with: git ==
  ~$ (git) add foo
  fatal: pathspec 'foo' did not match any files
  ~$ (git) exit
== exit with: git ==
~$
```

- Displays a title when entering with
- Terminal title changes to `with: git`
- All output is indented by 2 spaces
- Maintains your original prompt, so custom prompts work seamlessly
- Type `exit` to leave the session

## Installation

### One-liner Install (Recommended)

```bash
curl -sSL https://raw.githubusercontent.com/vanpeiyu/with/main/install.sh | bash
```

### Manual Installation

1. Download the binary for your platform from [Releases](https://github.com/vanpeiyu/with/releases)
2. Make it executable: `chmod +x with-*`
3. Move to a directory in your PATH: `sudo mv with-* /usr/local/bin/with`

### Build from Source

Requires Go 1.21 or later.

```bash
git clone https://github.com/vanpeiyu/with.git
cd with
make build
make install
```

## Uninstallation

```bash
sudo rm /usr/local/bin/with
```

Or if installed from source:

```bash
make uninstall
```

## Usage

### Basic Usage

```bash
with <prefix> [args...]
```

### Options

- `-h, --help`: Show help message
- `-v, --version`: Show version information

### Examples

#### Git Operations

```bash
with git
add .
commit -m "fix bug123"
push origin HEAD:feature
exit
```

#### Docker Operations

```bash
with docker
build -t myapp:latest .
run -d -p 8080:80 myapp:latest
ps
exit
```

#### Kubernetes Operations

```bash
with kubectl --namespace=production
get pods
logs my-pod
exit
```

## Manual Page

For detailed information, see the man page:

```bash
man with
```

## Supported Platforms

- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64)

## License

MIT License
