# internal/aquarium/

水槽を置くパッケージ。`fish` を import して魚を動かし、魚の状態をまとめる。

- 魚の状態を触るのは水槽の goroutine だけにする(ロックなし)
- 描画用の interface をここに定義し、水槽の goroutine が呼ぶ。実装は描画側(`tui`)が持つ
- `tcell` と `tui` は import しない
- 魚が水槽に位置を報告するときの値の型をどこに置くかは、段階 2 で決める
- 実装は持ち主が書く(段階 2 から)
