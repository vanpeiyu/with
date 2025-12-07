# with コマンド

多くのCLIツールは、固有のプレフィックスのあとに具体的な操作を入力することで、コマンドを実行します。

```bash
git add .
git commit -m "fix bug123"
git push origin HEAD:feature
```

```bash
docker build -t myapp:latest .
docker run -d -p 8080:80 myapp:latest
```

`with`コマンドは、プレフィックスがあらかじめ入力されたシェルを提供し、複雑なコマンド入力を簡便化します。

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

`with`コマンドを使用することで、同じプレフィックスを繰り返し入力する手間が省け、作業効率が向上します。

プレフィックスが指定されている間は、シェルの見た目が変化します。

```
~$ with git
== with: git ==
  ~$ (git) add foo
  fatal: pathspec 'foo' did not match any files
  ~$ (git) exit
== exit with: git ==
~$
```

- withに入る際、タイトルを表示します。
- ターミナルタイトルが `with: git` といった形に変化します。
- 標準出力のすべての内容が、2文字字下げされて表示されます。
- もとのプロンプトを維持する形で表示するので、プロンプトをカスタマイズしていても安心です。
- `exit` コマンドを入力することで、セッションを抜けます。

## インストール方法

### ワンライナーインストール（推奨）

```bash
curl -sSL https://raw.githubusercontent.com/vanpeiyu/with/main/install.sh | bash
```

### 手動インストール

1. [Releases](https://github.com/vanpeiyu/with/releases)から、お使いのプラットフォームに対応したバイナリをダウンロード
2. バイナリに実行権限を付与: `chmod +x with-*`
3. パスの通った場所に移動: `sudo mv with-* /usr/local/bin/with`

### ソースからビルド

Go 1.21以上が必要です。

```bash
git clone https://github.com/vanpeiyu/with.git
cd with
make build
make install
```

## アンインストール方法

```bash
sudo rm /usr/local/bin/with
```

または、ソースからインストールした場合:

```bash
make uninstall
```

## 使い方

### 基本的な使い方

```bash
with <プレフィックス> [引数...]
```

### オプション

- `-h, --help`: ヘルプメッセージを表示
- `-v, --version`: バージョン情報を表示

### 使用例

#### Gitの操作

```bash
with git
add .
commit -m "fix bug123"
push origin HEAD:feature
exit
```

#### Dockerの操作

```bash
with docker
build -t myapp:latest .
run -d -p 8080:80 myapp:latest
ps
exit
```

#### Kubernetesの操作

```bash
with kubectl --namespace=production
get pods
logs my-pod
exit
```

## マニュアルページ

詳細な情報は、manコマンドで確認できます:

```bash
man with
```

## 動作環境

- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64)

## ライセンス

MIT License
