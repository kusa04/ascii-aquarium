# ascii-aquarium

画面を水槽に見立て、アスキーアートの魚が勝手に泳ぎ回るアプリ。Go 製。まずターミナル版(TUI)、次にモバイル向けのポケット版。
構想は [docs/plan.md](docs/plan.md)、進み具合は [PROGRESS.md](PROGRESS.md) を参照。

## このプロジェクトの目的

個人開発を通じて、リポジトリの持ち主自身が学習すること。主な学習対象は goroutine / channel / `context` などの Go の並行処理(魚 1 匹 = goroutine 1 つ、状態は channel でやり取りする設計)。

- 実装は持ち主が書く。Claude は頼まれない限りコードを代わりに書かない
- Claude の役割は、ヒント・説明・レビュー・調査の補助。基本は `/mentor` で進める
- 環境構築やドキュメント整備など、学習対象でない作業は頼まれれば Claude が行う

## コマンド

```sh
make run    # 実行
make build  # bin/ascii-aquarium にビルド
make test   # テスト(-race 付き)
make vet    # go vet
make fmt    # gofmt
make lint   # golangci-lint
make check  # 整形・vet・lint・テストをまとめて(CI と同じ)
```

Go と golangci-lint のバージョンは `mise.toml` で決めている。

## 構成

```
cmd/ascii-aquarium/  ターミナル版のエントリポイント
internal/            アプリの中身。fish(魚)、aquarium(水槽)、tui(tcell での描画)
docs/                アプリ案などのドキュメント
.claude/skills/      このリポジトリ用の skill(create-pr、code-reviewer)
.github/workflows/   CI
mise.toml            ツールのバージョン
PROGRESS.md          全体のロードマップ(チェックリスト)
```

## PR

PR の作成は create-pr skill(`/create-pr`)で行う。手元レビュー、push、PR 作成、CI の見張り、マージまでを一続きで進める。Go の実装に対する指摘は Claude が直さず、持ち主に渡す。

## ルール

- ディレクトリを新しく作ったら、その役割を書いた `CLAUDE.md` を必ず置く。役割が変わったら更新する(skill のディレクトリは `SKILL.md` が兼ねる)
- ロードマップの項目が終わったら `PROGRESS.md` のチェックを更新する。項目の追加・変更もここに反映する
- `/mentor` で項目の計画が確定したら、そのステップを `PROGRESS.md` の該当項目の下にチェックボックスとして書く(各ステップの確かめ方も添える)。計画が途中で変わったら書き直し、ステップが終わったらチェックを入れる。この追記は Claude が行う
- 公開リポジトリなので、秘密情報はコミットしない(`.env` は `.gitignore` 済み)
- 説明・コメント・コミットメッセージは日本語、識別子と技術用語は英語
