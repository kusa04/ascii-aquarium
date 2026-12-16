# internal/

アプリの中身(魚、水槽、描画)を置くディレクトリ。`internal/` の配下は、このリポジトリの外から import できない。

```
fish/      魚の domain
aquarium/  水槽。描画用の interface もここに置く
tui/       tcell を使ったターミナルへの描画
```

## 依存の向き

```
cmd/ascii-aquarium → tui → aquarium → fish
cmd/ascii-aquarium → aquarium
```

- 矢印は一方向。逆向きの import はしない(`fish` は `aquarium` を、`aquarium` は `tui` を import しない)
- `aquarium` と `fish` は `tcell` を import しない。描画を差し替えられるようにするため(段階 6 で Ebitengine 用の描画パッケージを足す)
- 描画の実装を作って `aquarium` に渡すのは `cmd/` の `main`
- パッケージを追加したら、ここの一覧と、そのディレクトリの `CLAUDE.md` を更新する
