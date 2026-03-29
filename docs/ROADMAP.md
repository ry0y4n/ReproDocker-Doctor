# ReproDocker Doctor — 開発ロードマップ

**Version:** 1.0.0-draft
**Date:** 2026-03-29

---

## 1. 全体タイムライン（8週間 MVP）

```mermaid
gantt
    title ReproDocker Doctor — MVP 開発タイムライン
    dateFormat  YYYY-MM-DD
    axisFormat  %m/%d

    section Week 1: ビルド実行
    プロジェクトセットアップ           :w1a, 2026-03-30, 2d
    CLI骨格 (cobra)                   :w1b, after w1a, 1d
    Build Engine実装                  :w1c, after w1b, 2d
    2回ビルド + イメージタグ管理       :w1d, after w1c, 2d

    section Week 2: diffoci統合
    diffoci アダプタ実装               :w2a, 2026-04-06, 2d
    diffoci出力パース                 :w2b, after w2a, 2d
    StructuredDiff型マッピング         :w2c, after w2b, 1d
    Markdownレポート雛形              :w2d, after w2c, 2d

    section Week 3: 差分分類
    分類ルールYAML設計                :w3a, 2026-04-13, 1d
    Classifier Engine実装            :w3b, after w3a, 3d
    TS/PKG/ARC/ORD/NET/ENV ルール    :w3c, after w3b, 3d

    section Week 4: 処方箋DB
    処方箋DB YAML設計                 :w4a, 2026-04-20, 1d
    Prescription Engine実装          :w4b, after w4a, 2d
    SOURCE_DATE_EPOCH処方箋           :w4c, after w4b, 1d
    パッケージピン留め処方箋           :w4d, after w4c, 1d
    その他処方箋                      :w4e, after w4d, 2d

    section Week 5: LLM連携
    LLM Engine インターフェース       :w5a, 2026-04-27, 1d
    差分要約プロンプト設計             :w5b, after w5a, 2d
    PR文面生成                        :w5c, after w5b, 2d
    フォールバック実装                :w5d, after w5c, 2d

    section Week 6: GitHub Action
    Scoring Engine実装               :w6a, 2026-05-04, 2d
    バッジSVG生成                     :w6b, after w6a, 1d
    GitHub Action YAML               :w6c, after w6b, 2d
    PRコメント投稿                    :w6d, after w6c, 2d

    section Week 7: 検証
    Python サンプル検証               :w7a, 2026-05-11, 2d
    Node.js サンプル検証              :w7b, after w7a, 2d
    Go サンプル検証                   :w7c, after w7b, 3d

    section Week 8: リリース
    ドキュメント整備                   :w8a, 2026-05-18, 2d
    GoReleaser設定                    :w8b, after w8a, 1d
    初回リリース (v0.1.0)             :milestone, w8c, 2026-05-22, 0d
    バッジ配布・告知                   :w8d, after w8c, 2d
```

---

## 2. 週次詳細計画

### Week 1: 2回ビルド実行（Docker/buildx）、成果物取得

```mermaid
flowchart TD
    W1["Week 1"] --> W1A["Go module初期化<br/>ディレクトリ構成作成"]
    W1A --> W1B["cobra CLIセットアップ<br/>run / diff / version コマンド"]
    W1B --> W1C["Build Engine<br/>docker buildx呼び出し"]
    W1C --> W1D["2回ビルド実行<br/>--no-cache強制"]
    W1D --> W1E["BuildSnapshot記録<br/>環境情報保存"]

    W1 --> W1T["テスト"]
    W1T --> W1T1["Build Engine Unit Test"]
    W1T --> W1T2["CLI コマンドテスト"]
```

**成果物:**

- [x] `go.mod`, `go.sum` 初期化
- [x] `cmd/reprodoctor/main.go`
- [x] `internal/cli/` — cobra セットアップ
- [x] `internal/build/engine.go` — 2回ビルド実行
- [x] ビルドスナップショット記録

**完了条件:**

- `reprodoctor run -f Dockerfile .` で2つのイメージが生成される
- ビルドログとスナップショットが記録される

---

### Week 2: diffoci統合、HTML/Markdownレポート雛形

```mermaid
flowchart TD
    W2["Week 2"] --> W2A["diffoci バイナリ検出<br/>バージョン確認"]
    W2A --> W2B["DiffociAdapter実装<br/>JSON出力パース"]
    W2B --> W2C["StructuredDiff型<br/>マッピング"]
    W2C --> W2D["Markdownテンプレート<br/>作成"]
    W2D --> W2E["Report Engine<br/>基本実装"]
```

**成果物:**

- [x] `internal/diff/diffoci.go` — diffoci アダプタ
- [x] `internal/diff/types.go` — 差分データ型
- [x] `internal/report/markdown.go` — Markdown レポート
- [x] `data/templates/report.md.tmpl`

**完了条件:**

- 2つのイメージの差分がJSON形式で取得できる
- Markdownレポートの雛形が出力される

---

### Week 3: 差分カテゴリ分類（時刻/順序/パッケージ/アーカイブ）

```mermaid
flowchart TD
    W3["Week 3"] --> W3A["分類ルールYAML<br/>スキーマ設計"]
    W3A --> W3B["ルールローダー実装"]
    W3B --> W3C["Classifier Engine<br/>コア実装"]
    W3C --> W3D["各カテゴリルール<br/>実装"]

    W3D --> W3D1["TS: タイムスタンプ"]
    W3D --> W3D2["PKG: パッケージ"]
    W3D --> W3D3["ARC: アーカイブ"]
    W3D --> W3D4["ORD: 順序"]
    W3D --> W3D5["NET: ネットワーク"]
    W3D --> W3D6["ENV: 環境"]
```

**成果物:**

- [x] `data/rules/*.yaml` — 全カテゴリのルール定義
- [x] `internal/classify/engine.go` — Classifier Engine
- [x] `internal/classify/rules.go` — ルールローダー・評価器

**完了条件:**

- テスト用差分データに対して正しいカテゴリが付与される
- 分類結果がMarkdownレポートに統合される

---

### Week 4: "処方箋DB"（対策集）実装

```mermaid
flowchart TD
    W4["Week 4"] --> W4A["処方箋YAML<br/>スキーマ設計"]
    W4A --> W4B["Prescription Engine<br/>実装"]
    W4B --> W4C["カテゴリ別処方箋"]

    W4C --> W4C1["TS: SOURCE_DATE_EPOCH<br/>BuildKit repro policy"]
    W4C --> W4C2["PKG: バージョンピン留め<br/>lockfile利用"]
    W4C --> W4C3["ARC: tar/gzip<br/>オプション指定"]
    W4C --> W4C4["ORD: LC_ALL=C sort"]
    W4C --> W4C5["NET: ハッシュ検証<br/>vendoring"]
    W4C --> W4C6["ENV: .env固定<br/>マルチステージ"]

    W4B --> W4D["処方箋マッチング<br/>テスト"]
```

**成果物:**

- [x] `data/prescriptions/*.yaml` — 全カテゴリの処方箋
- [x] `internal/prescribe/engine.go` — Prescription Engine
- [x] 処方箋がレポートに統合

**完了条件:**

- 各カテゴリに対応する処方箋が提示される
- Dockerfileの修正前/後の例が含まれる

---

### Week 5: LLM要約・PR文生成（任意）

```mermaid
flowchart TD
    W5["Week 5"] --> W5A["LLM Engine<br/>インターフェース定義"]
    W5A --> W5B["OpenAI プロバイダ実装"]
    W5B --> W5C["差分要約<br/>プロンプト設計"]
    W5C --> W5D["PR文面生成<br/>プロンプト設計"]
    W5D --> W5E["フォールバック<br/>ルールベースのみ"]

    W5B --> W5F["プロバイダ抽象化<br/>(Anthropic等対応準備)"]
```

**成果物:**

- [x] `internal/llm/engine.go` — LLM Engine
- [x] `internal/llm/summarize.go` — 要約機能
- [x] `internal/llm/prgen.go` — PR文面生成

**完了条件:**

- `--llm` フラグで人間向け要約がレポートに含まれる
- LLM未利用時もレポートが正常に生成される

---

### Week 6: GitHub Action化（PRにレポート貼付）

```mermaid
flowchart TD
    W6["Week 6"] --> W6A["Scoring Engine<br/>実装"]
    W6A --> W6B["バッジSVG<br/>テンプレート"]
    W6B --> W6C["GitHub Action<br/>action.yml"]
    W6C --> W6D["PRコメント<br/>投稿機能"]
    W6D --> W6E["Status Check<br/>連携"]
```

**成果物:**

- [x] `internal/score/engine.go` — Scoring Engine
- [x] `data/templates/badge.svg.tmpl` — バッジテンプレート
- [x] `action/action.yml` — GitHub Action定義
- [x] `action/entrypoint.sh`

**完了条件:**

- GitHub ActionとしてPRにレポートがコメントされる
- 閾値下回り時にStatus Checkが失敗する

---

### Week 7: 主要言語サンプルで検証

```mermaid
flowchart TD
    W7["Week 7"] --> W7A["Python サンプル<br/>(pip + apt)"]
    W7A --> W7B["Node.js サンプル<br/>(npm + apt)"]
    W7B --> W7C["Go サンプル<br/>(go mod + apt)"]
    W7C --> W7D["結果分析・<br/>ルール調整"]
    W7D --> W7E["ドキュメント更新<br/>Known Issues"]
```

**サンプルDockerfile例:**

| 言語    | 特徴                         | 期待される差分カテゴリ |
| ------- | ---------------------------- | ---------------------- |
| Python  | pip install (バージョン浮動) | PKG, TS                |
| Node.js | npm install (lockfileなし)   | PKG, TS, ORD           |
| Go      | go mod download              | TS, ARC                |

**完了条件:**

- 3言語のサンプルで正しく差分が分類される
- 処方箋が実用的であることを検証

---

### Week 8: 初回リリース、バッジ配布

```mermaid
flowchart TD
    W8["Week 8"] --> W8A["README.md整備"]
    W8A --> W8B["CONTRIBUTING.md"]
    W8B --> W8C["GoReleaser設定"]
    W8C --> W8D["v0.1.0 タグ + リリース"]
    W8D --> W8E["GitHub Marketplace<br/>Action公開"]
    W8E --> W8F["X/Twitter告知"]
    W8F --> W8G["Hacker News投稿"]
```

**リリースチェックリスト:**

- [ ] README.md にインストール方法、使い方、バッジ例
- [ ] CONTRIBUTING.md
- [ ] LICENSE (MIT)
- [ ] GoReleaser でマルチプラットフォームバイナリ
- [ ] Homebrew Formula
- [ ] Docker Image (ghcr.io)
- [ ] GitHub Action Marketplace公開
- [ ] v0.1.0 GitHub Release

---

## 3. フェーズロードマップ（長期）

```mermaid
timeline
    title ReproDocker Doctor ロードマップ

    section Phase 1 - MVP (v0.1)
        Week 1-4 : コア機能実装
                  : ビルド + diff + 分類 + 処方箋
        Week 5-6 : LLM + CI連携
                  : GitHub Action + バッジ
        Week 7-8 : 検証 + リリース
                  : v0.1.0 リリース

    section Phase 2 - Growth (v0.2)
        Month 3-4 : HTMLインタラクティブレポート
                   : カスタムルールプラグイン
                   : podman / nerdctl 対応
                   : 日本語対応(i18n)

    section Phase 3 - Enterprise (v0.3)
        Month 5-6 : SLSA Attestation連携
                   : SBOM統合
                   : Dockerfile自動修正PR
                   : VS Code拡張

    section Phase 4 - Ecosystem (v1.0)
        Month 7-9 : Web Dashboard
                   : Organization-wide スコア
                   : カスタムポリシー
                   : v1.0 安定版リリース
```

---

## 4. マイルストーン定義

```mermaid
flowchart LR
    M1["v0.1.0<br/>MVP"] --> M2["v0.2.0<br/>Growth"]
    M2 --> M3["v0.3.0<br/>Enterprise"]
    M3 --> M4["v1.0.0<br/>Stable"]

    M1 --- M1D["コアCLI<br/>基本レポート<br/>GitHub Action"]
    M2 --- M2D["HTML レポート<br/>プラグイン<br/>マルチランタイム"]
    M3 --- M3D["SLSA/SBOM<br/>自動修正PR<br/>VS Code"]
    M4 --- M4D["Web Dashboard<br/>Org スコア<br/>安定API"]
```

| マイルストーン     | バージョン | 予定    | 主な機能                           |
| ------------------ | ---------- | ------- | ---------------------------------- |
| MVP Release        | v0.1.0     | Week 8  | コアCLI, レポート, Action          |
| Growth Release     | v0.2.0     | Month 4 | HTML, プラグイン, マルチランタイム |
| Enterprise Release | v0.3.0     | Month 6 | SLSA, SBOM, 自動PR                 |
| Stable Release     | v1.0.0     | Month 9 | Web Dashboard, 安定API             |

---

## 5. リスク・依存タイムライン

```mermaid
flowchart TD
    subgraph "Critical Path"
        CP1["Build Engine"] --> CP2["Diff Engine"]
        CP2 --> CP3["Classifier"]
        CP3 --> CP4["Prescription"]
        CP4 --> CP5["Report"]
    end

    subgraph "Parallel Tracks"
        PT1["LLM Engine<br/>(Week 5, 独立)"]
        PT2["Scoring + Badge<br/>(Week 6, Diff依存)"]
        PT3["GitHub Action<br/>(Week 6, Report依存)"]
    end

    CP2 --> PT2
    CP5 --> PT3

    subgraph "Risk Items"
        R1["⚠️ diffoci API変更"]
        R2["⚠️ BuildKit repro policy変更"]
        R3["⚠️ LLM API不安定"]
    end

    style R1 fill:#FFE0B2
    style R2 fill:#FFE0B2
    style R3 fill:#FFE0B2
```
