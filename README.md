# ascii-aquarium

画面を水槽に見立て、アスキーアートの魚が勝手に泳ぎ回る、眺めて楽しいアプリ。
魚 1 匹ごとに goroutine が自分で考えて動く。Go の goroutine と channel を学ぶための個人開発。

```
><>        ><((°>
     <°)))><          o
)(  )(               。
```

アプリの構想は [docs/plan.md](docs/plan.md)、進み具合は [PROGRESS.md](PROGRESS.md) を参照。

## 必要なもの

- Go と golangci-lint。バージョンは `mise.toml` にあり、[mise](https://mise.jdx.dev/) を使っていれば `mise install` で揃う

## 使い方

```sh
make check  # 整形・vet・lint・テストをまとめて(CI と同じ)
make run    # 実行
make build  # bin/ascii-aquarium にビルド
make test   # テスト(-race 付き)
make vet    # go vet
make fmt    # gofmt
make lint   # golangci-lint
```

## 構成

```
cmd/ascii-aquarium/  ターミナル版のエントリポイント
docs/plan.md         アプリ案
PROGRESS.md          全体のロードマップ(チェックリスト)
```
